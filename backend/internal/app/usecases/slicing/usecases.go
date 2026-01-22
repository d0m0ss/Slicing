package slicing

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"

	"github.com/google/uuid"

	"slicing/internal/app/entities"
)

type UseCases struct {
	slicingRepo Repository
}

func New(repo Repository) *UseCases {
	return &UseCases{slicingRepo: repo}
}

// CreateJob creates a job with details.
func (uc *UseCases) CreateJob(ctx context.Context, materialID string, settings entities.JobSettings, details []entities.CreateDetailDTO) (string, error) {
	if materialID == "" {
		return "", errors.New("material_id is required")
	}
	if len(details) == 0 {
		return "", errors.New("details are required")
	}
	if settings.CuttingSpeed <= 0 {
		settings.CuttingSpeed = 1000 // sane default mm/min
	}
	return uc.slicingRepo.CreateJob(ctx, materialID, settings, details)
}

// RunJob runs packing algorithm synchronously and stores layout.
func (uc *UseCases) RunJob(ctx context.Context, jobID string) (*entities.LayoutResult, error) {
	job, details, material, err := uc.slicingRepo.GetJobWithDetails(ctx, jobID)
	if err != nil {
		return nil, err
	}

	if job.Status == entities.JobStatusDone {
		return uc.GetResult(ctx, jobID)
	}

	if err := uc.slicingRepo.UpdateJobStatus(ctx, jobID, entities.JobStatusRunning); err != nil {
		return nil, err
	}

	sheets, placements, layout, err := runPacking(*material, job.Settings, details)
	if err != nil {
		_ = uc.slicingRepo.UpdateJobStatus(ctx, jobID, entities.JobStatusFailed)
		return nil, err
	}

	if err := uc.slicingRepo.SaveLayout(ctx, jobID, sheets, placements); err != nil {
		_ = uc.slicingRepo.UpdateJobStatus(ctx, jobID, entities.JobStatusFailed)
		return nil, err
	}

	if err := uc.slicingRepo.UpdateJobStatus(ctx, jobID, entities.JobStatusDone); err != nil {
		return nil, err
	}

	return layout, nil
}

// GetResult loads stored layout for job.
func (uc *UseCases) GetResult(ctx context.Context, jobID string) (*entities.LayoutResult, error) {
	sheets, placements, material, err := uc.slicingRepo.LoadLayout(ctx, jobID)
	if err != nil {
		return nil, err
	}
	return buildLayoutResult(jobID, *material, sheets, placements), nil
}

// CalculateCost calculates price based on stored layout.
func (uc *UseCases) CalculateCost(ctx context.Context, jobID string) (*entities.CostBreakdown, error) {
	sheets, _, material, err := uc.slicingRepo.LoadLayout(ctx, jobID)
	if err != nil {
		return nil, err
	}

	var materialCost float64
	var totalPerimeter float64

	for _, s := range sheets {
		sheetArea := float64(s.SheetLength * s.SheetWidth)
		fullSheetArea := float64(material.SheetLength * material.SheetWidth)
		sheetCost := material.PricePerSheet * (sheetArea / fullSheetArea)
		materialCost += sheetCost

		per := float64(s.SheetLength*2 + s.SheetWidth*2)
		totalPerimeter += per
	}

	cuttingSpeed := 1000.0
	timeMinutes := totalPerimeter / cuttingSpeed
	cuttingCost := timeMinutes * material.CuttingCostPerMin

	laborCost := material.LaborCostPerJob

	base := materialCost + cuttingCost + laborCost
	total := math.Round(base * 1.30)
	markup := total - base

	return &entities.CostBreakdown{
		MaterialCost: materialCost,
		CuttingCost:  cuttingCost,
		LaborCost:    laborCost,
		MarkupAmount: markup,
		Total:        total,
	}, nil
}

func (uc *UseCases) ListMaterials(ctx context.Context) ([]entities.Material, error) {
	return uc.slicingRepo.ListMaterials(ctx)
}

// ---------------- Packing algorithm (simplified shelf/strip) ----------------

type normalizedDetail struct {
	ID         entities.Detail
	OrigLength int
	OrigWidth  int
}

func runPacking(material entities.Material, settings entities.JobSettings, details []entities.Detail) ([]entities.Sheet, []entities.Placement, *entities.LayoutResult, error) {
	var items []normalizedDetail
	for _, d := range details {
		if d.Length <= 0 || d.Width <= 0 || d.Qty <= 0 {
			return nil, nil, nil, errors.New("invalid detail dimensions or qty")
		}
		for i := 0; i < d.Qty; i++ {
			items = append(items, normalizedDetail{
				ID:         d,
				OrigLength: d.Length,
				OrigWidth:  d.Width,
			})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		ai := max(items[i].OrigLength, items[i].OrigWidth)
		aj := max(items[j].OrigLength, items[j].OrigWidth)
		return ai > aj
	})

	var sheets []entities.Sheet
	var placements []entities.Placement

	sheetLength := material.SheetLength
	sheetWidth := material.SheetWidth

	currentSheetIndex := 0
	currentY := 0
	currentRowHeight := 0
	currentX := 0
	sheetMaxHeight := make(map[int]int)

	newSheet := func() entities.Sheet {
		s := entities.Sheet{
			ID:          uuid.New(),
			SheetIndex:  currentSheetIndex,
			SheetLength: sheetLength,
			SheetWidth:  sheetWidth,
		}
		sheets = append(sheets, s)
		currentX = 0
		currentY = 0
		currentRowHeight = 0
		sheetMaxHeight[currentSheetIndex] = 0
		return s
	}

	if len(items) > 0 {
		newSheet()
	}

	var placementIndex int

	kerf := int(math.Round(settings.Kerf))

	for _, it := range items {
		origL := it.OrigLength
		origW := it.OrigWidth

		qLenA, qWidA, errA := quantizeDetail(material, origL, origW)
		qLenB, qWidB, errB := 0, 0, error(nil)
		if settings.AllowRotation {
			qLenB, qWidB, errB = quantizeDetail(material, origW, origL)
		}

		var chosenRot bool
		var checkW, checkH int

		fitsA := errA == nil && qLenA <= sheetLength && qWidA <= sheetWidth
		fitsB := settings.AllowRotation && errB == nil && qLenB <= sheetLength && qWidB <= sheetWidth

		if fitsA && fitsB {
			if qLenB < qLenA || (qLenB == qLenA && qWidB < qWidA) {
				chosenRot = true
				checkW, checkH = qLenB, qWidB
			} else {
				chosenRot = false
				checkW, checkH = qLenA, qWidA
			}
		} else if fitsA {
			chosenRot = false
			checkW, checkH = qLenA, qWidA
		} else if fitsB {
			chosenRot = true
			checkW, checkH = qLenB, qWidB
		} else {
			log.Printf("packing fail: material=%s sheet=%dx%d kerf=%d detail(orig)=%dx%d quantizedA=%dx%d errA=%v quantizedB=%dx%d errB=%v allowRot=%v",
				material.Name, sheetLength, sheetWidth, kerf, origL, origW, qLenA, qWidA, errA, qLenB, qWidB, errB, settings.AllowRotation)
			return nil, nil, nil, errors.New("detail exceeds sheet size after quantization")
		}

		var w, h int
		if chosenRot {
			w, h = origW, origL
		} else {
			w, h = origL, origW
		}

		neededWidth := checkW
		if currentX > 0 {
			neededWidth += kerf
		}
		if currentX+neededWidth > sheetLength {
			currentY += currentRowHeight + kerf
			currentX = 0
			currentRowHeight = 0
		}

		if currentY+checkH > sheetWidth {
			currentSheetIndex++
			newSheet()
		}

		sheet := &sheets[len(sheets)-1]

		placement := entities.Placement{
			ID:             uuid.New(),
			JobID:          uuid.Nil,
			SheetID:        sheet.ID,
			PlacementIndex: placementIndex,
			DetailID:       &it.ID.ID,
			QtyPlaced:      1,
			X:              currentX,
			Y:              currentY,
			W:              w,
			H:              h,
			Rotation:       chosenRot,
		}
		placements = append(placements, placement)
		placementIndex++

		actualHeight := currentY + checkH
		if actualHeight > sheetMaxHeight[currentSheetIndex] {
			sheetMaxHeight[currentSheetIndex] = actualHeight
		}

		if checkH > currentRowHeight {
			currentRowHeight = checkH
		}

		if checkW == sheetLength {
			currentY += currentRowHeight + kerf
			currentX = 0
			currentRowHeight = 0
		} else {
			currentX += checkW + kerf
		}
	}

	for i := range sheets {
		if maxH, ok := sheetMaxHeight[sheets[i].SheetIndex]; ok && maxH > 0 {
			sheets[i].SheetWidth = maxH
		}
	}

	for i := range sheets {
		var usedArea int64
		sheetArea := int64(sheets[i].SheetLength * sheets[i].SheetWidth)

		for _, p := range placements {
			if p.SheetID == sheets[i].ID {
				usedArea += int64(p.W * p.H)
			}
		}

		sheets[i].UsedArea = usedArea
		sheets[i].WasteArea = sheetArea - usedArea
	}

	layout := buildLayoutResult("", material, sheets, placements)
	return sheets, placements, layout, nil
}

func quantizeDetail(material entities.Material, length, width int) (int, int, error) {

	qh := width
	if material.StepHeight != nil {
		step := *material.StepHeight
		if step > 0 {

			qh = int(math.Ceil(float64(width)/float64(step))) * step
		}
	}
	if qh > max(material.SheetWidth, material.SheetLength) {
		return 0, 0, fmt.Errorf("detail height %d after quantization exceeds material maximum step coverage", qh)
	}

	return length, qh, nil
}

func buildLayoutResult(jobID string, material entities.Material, sheets []entities.Sheet, placements []entities.Placement) *entities.LayoutResult {
	var totalArea, usedArea, wasteArea int64
	layoutSheets := make([]entities.LayoutSheet, 0, len(sheets))

	for _, s := range sheets {
		area := int64(s.SheetLength * s.SheetWidth)
		totalArea += area
		usedArea += s.UsedArea
		wasteArea += s.WasteArea

		ls := entities.LayoutSheet{
			SheetIndex: s.SheetIndex,
			Length:     s.SheetLength,
			Width:      s.SheetWidth,
			UsedArea:   s.UsedArea,
			WasteArea:  s.WasteArea,
		}

		for _, p := range placements {
			if p.SheetID == s.ID {
				if p.DetailID == nil {
					continue
				}
				ls.Placements = append(ls.Placements, entities.Placement2D{
					DetailID: *p.DetailID,
					X:        p.X,
					Y:        p.Y,
					W:        p.W,
					H:        p.H,
					Rotation: p.Rotation,
				})
			}
		}

		layoutSheets = append(layoutSheets, ls)
	}

	var jid uuid.UUID
	if jobID != "" {
		parsed, err := uuid.Parse(jobID)
		if err == nil {
			jid = parsed
		}
	}

	return &entities.LayoutResult{
		JobID:       jid,
		Material:    material,
		Sheets:      layoutSheets,
		TotalSheets: len(sheets),
		TotalArea:   totalArea,
		UsedArea:    usedArea,
		WasteArea:   wasteArea,
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
