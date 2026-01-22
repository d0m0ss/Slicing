// TypeScript типы, синхронизированные с backend entities

export interface Material {
  id: string;
  name: string;
  sheet_length: number;
  sheet_width: number;
  thickness: number;
  step_height?: number;
  price_per_sheet: number;
  cutting_cost_per_min: number;
  labor_cost_per_job: number;
}

export interface CreateDetailDTO {
  length: number;
  width: number;
  qty: number;
}

export interface JobSettings {
  kerf: number;
  allow_rotation: boolean;
  cutting_speed: number;
}

export interface Placement2D {
  detail_id: string;
  x: number;
  y: number;
  w: number;
  h: number;
  rotation: boolean;
}

export interface LayoutSheet {
  sheet_index: number;
  length: number;
  width: number;
  placements: Placement2D[];
  used_area: number;
  waste_area: number;
}

export interface LayoutResult {
  job_id: string;
  material: Material;
  sheets: LayoutSheet[];
  total_sheets: number;
  total_area: number;
  used_area: number;
  waste_area: number;
}

export interface CostBreakdown {
  material_cost: number;
  cutting_cost: number;
  labor_cost: number;
  markup_amount: number;
  total: number;
}

export interface CreateJobRequest {
  material_id: string;
  settings: JobSettings;
  details: CreateDetailDTO[];
}
