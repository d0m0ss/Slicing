import { useJob } from '../../context/JobContext';
import { formatPrice } from '../../utils/formatters';

interface CostModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export function CostModal({ isOpen, onClose }: CostModalProps) {
  const { state } = useJob();

  if (!isOpen || !state.cost) {
    return null;
  }

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        {/* Overlay */}
        <div
          className="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75"
          onClick={onClose}
        ></div>

        {/* Modal */}
        <div className="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div className="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-lg font-semibold text-gray-900">Расчет стоимости</h3>
              <button
                onClick={onClose}
                className="text-gray-400 hover:text-gray-500"
              >
                <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M6 18L18 6M6 6l12 12"
                  />
                </svg>
              </button>
            </div>

            <div className="space-y-4">
              {/* Материал */}
              <div className="py-2 border-b border-gray-200">
                <div className="flex justify-between items-center mb-2">
                  <div>
                    <div className="font-medium text-gray-900">Материал</div>
                    <div className="text-sm text-gray-500">
                      {state.layout?.total_sheets} лист(ов)
                    </div>
                  </div>
                  <div className="text-lg font-semibold text-gray-900">
                    {formatPrice(state.cost.material_cost)}
                  </div>
                </div>
                {state.layout && state.layout.sheets.length > 0 && (
                  <div className="mt-2 space-y-1 text-xs text-gray-600">
                    {state.layout.sheets.map((sheet, idx) => {
                      const fullSheetArea = state.layout!.material.sheet_length * state.layout!.material.sheet_width;
                      const actualSheetArea = sheet.length * sheet.width;
                      const sheetCost = state.layout!.material.price_per_sheet * (actualSheetArea / fullSheetArea);
                      const isReduced = actualSheetArea < fullSheetArea;
                      
                      return (
                        <div key={idx} className="flex justify-between">
                          <span>
                            Лист {idx + 1}: {sheet.length}×{sheet.width}мм
                            {isReduced && (
                              <span className="text-blue-600 ml-1">
                                (вместо {state.layout!.material.sheet_length}×{state.layout!.material.sheet_width}мм)
                              </span>
                            )}
                          </span>
                          <span className="font-medium">
                            {formatPrice(sheetCost)}
                            {isReduced && (
                              <span className="text-gray-400 ml-1">
                                (вместо {formatPrice(state.layout!.material.price_per_sheet)})
                              </span>
                            )}
                          </span>
                        </div>
                      );
                    })}
                  </div>
                )}
              </div>

              {/* Резка */}
              <div className="flex justify-between items-center py-2 border-b border-gray-200">
                <div>
                  <div className="font-medium text-gray-900">Резка</div>
                  <div className="text-sm text-gray-500">Время резки × стоимость за минуту</div>
                </div>
                <div className="text-lg font-semibold text-gray-900">
                  {formatPrice(state.cost.cutting_cost)}
                </div>
              </div>

              {/* Работа */}
              <div className="flex justify-between items-center py-2 border-b border-gray-200">
                <div>
                  <div className="font-medium text-gray-900">Работа</div>
                  <div className="text-sm text-gray-500">Фиксированная стоимость</div>
                </div>
                <div className="text-lg font-semibold text-gray-900">
                  {formatPrice(state.cost.labor_cost)}
                </div>
              </div>

              {/* Наценка */}
              <div className="flex justify-between items-center py-2 border-b border-gray-200">
                <div>
                  <div className="font-medium text-gray-900">Наценка (30%)</div>
                  <div className="text-sm text-gray-500">
                    {(state.cost.material_cost + state.cost.cutting_cost + state.cost.labor_cost).toFixed(2)} ₽ × 30%
                  </div>
                </div>
                <div className="text-lg font-semibold text-orange-600">
                  {formatPrice(state.cost.markup_amount)}
                </div>
              </div>

              {/* Итого */}
              <div className="flex justify-between items-center py-4 bg-gray-50 rounded-lg px-4">
                <div className="text-xl font-semibold text-gray-900">ИТОГО:</div>
                <div className="text-2xl font-bold text-blue-600">
                  {formatPrice(state.cost.total)}
                </div>
              </div>
            </div>
          </div>

          <div className="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              onClick={onClose}
              className="btn-primary w-full sm:w-auto sm:ml-3"
            >
              Закрыть
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
