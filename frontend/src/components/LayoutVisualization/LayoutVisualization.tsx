import { useState } from 'react';
import { useJob } from '../../context/JobContext';
import { formatArea, formatPercent } from '../../utils/formatters';
import type { LayoutSheet } from '../../types';

export function LayoutVisualization() {
  const { state } = useJob();
  const [selectedSheetIndex, setSelectedSheetIndex] = useState(0);

  if (!state.layout || state.layout.sheets.length === 0) {
    return null;
  }

  const selectedSheet = state.layout.sheets[selectedSheetIndex];
  // Масштабирование для отображения (максимальная ширина 800px)
  const maxWidth = 800;
  const maxHeight = 600;
  const scale = Math.min(
    maxWidth / selectedSheet.length,
    maxHeight / selectedSheet.width,
    1 // Не увеличиваем больше оригинала
  );
  const displayWidth = selectedSheet.length * scale;
  const displayHeight = selectedSheet.width * scale;

  return (
    <div className="card">
      <h2 className="text-xl font-semibold mb-4">Результат раскроя</h2>

      {/* Tabs для переключения между листами */}
      <div className="mb-4 border-b border-gray-200">
        <nav className="-mb-px flex space-x-8">
          {state.layout.sheets.map((sheet, index) => (
            <button
              key={index}
              onClick={() => setSelectedSheetIndex(index)}
              className={`py-2 px-1 border-b-2 font-medium text-sm ${
                selectedSheetIndex === index
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }`}
            >
              Лист {index + 1}
            </button>
          ))}
        </nav>
      </div>

      {/* Визуализация выбранного листа */}
      <div className="mb-6">
        <div className="flex justify-center bg-gray-50 p-4 rounded-lg overflow-auto">
          <svg
            width={displayWidth}
            height={displayHeight}
            viewBox={`-20 -20 ${selectedSheet.length + 40} ${selectedSheet.width + 40}`}
            className="border-2 border-gray-300 bg-white"
            preserveAspectRatio="xMidYMid meet"
          >
            {/* Контур листа */}
            <rect
              x="0"
              y="0"
              width={selectedSheet.length}
              height={selectedSheet.width}
              fill="#f9fafb"
              stroke="#6b7280"
              strokeWidth="2"
            />
            
            {/* Размеры листа - сверху */}
            <text
              x={selectedSheet.length / 2}
              y={-5}
              textAnchor="middle"
              fontSize="12"
              fill="#374151"
              fontWeight="600"
            >
              {selectedSheet.length}×{selectedSheet.width}мм
            </text>
            
            {/* Размер по длине - снизу */}
            <line
              x1="0"
              y1={selectedSheet.width + 10}
              x2={selectedSheet.length}
              y2={selectedSheet.width + 10}
              stroke="#6b7280"
              strokeWidth="1"
            />
            <text
              x={selectedSheet.length / 2}
              y={selectedSheet.width + 22}
              textAnchor="middle"
              fontSize="11"
              fill="#6b7280"
            >
              {selectedSheet.length}мм
            </text>
            
            {/* Размер по ширине - слева */}
            <line
              x1="-10"
              y1="0"
              x2="-10"
              y2={selectedSheet.width}
              stroke="#6b7280"
              strokeWidth="1"
            />
            <text
              x="-12"
              y={selectedSheet.width / 2}
              textAnchor="middle"
              fontSize="11"
              fill="#6b7280"
              transform={`rotate(-90, -12, ${selectedSheet.width / 2})`}
            >
              {selectedSheet.width}мм
            </text>

            {/* Детали */}
            {selectedSheet.placements.map((placement, idx) => {
              const colors = [
                '#3b82f6',
                '#10b981',
                '#f59e0b',
                '#ef4444',
                '#8b5cf6',
                '#ec4899',
              ];
              const color = colors[idx % colors.length];

              return (
                <g key={idx}>
                  <rect
                    x={placement.x}
                    y={placement.y}
                    width={placement.w}
                    height={placement.h}
                    fill={color}
                    fillOpacity={0.7}
                    stroke="#1e40af"
                    strokeWidth="1"
                  />
                  <text
                    x={placement.x + placement.w / 2}
                    y={placement.y + placement.h / 2}
                    textAnchor="middle"
                    dominantBaseline="middle"
                    fontSize="12"
                    fill="#1e40af"
                    fontWeight="bold"
                  >
                    {placement.w}×{placement.h}
                  </text>
                </g>
              );
            })}
          </svg>
        </div>
      </div>

      {/* Метрики листа */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div className="bg-blue-50 p-4 rounded-lg">
          <div className="text-sm text-blue-600 font-medium">Использовано</div>
          <div className="text-2xl font-bold text-blue-900">
            {formatArea(selectedSheet.used_area)}
          </div>
          <div className="text-xs text-blue-600 mt-1">
            {formatPercent(
              selectedSheet.used_area,
              selectedSheet.length * selectedSheet.width
            )}
          </div>
        </div>
        <div className="bg-red-50 p-4 rounded-lg">
          <div className="text-sm text-red-600 font-medium">Отходы</div>
          <div className="text-2xl font-bold text-red-900">
            {formatArea(selectedSheet.waste_area)}
          </div>
          <div className="text-xs text-red-600 mt-1">
            {formatPercent(
              selectedSheet.waste_area,
              selectedSheet.length * selectedSheet.width
            )}
          </div>
        </div>
        <div className="bg-gray-50 p-4 rounded-lg">
          <div className="text-sm text-gray-600 font-medium">Общая площадь</div>
          <div className="text-2xl font-bold text-gray-900">
            {formatArea(selectedSheet.length * selectedSheet.width)}
          </div>
        </div>
      </div>

      {/* Общие метрики */}
      <div className="border-t border-gray-200 pt-4">
        <h3 className="font-semibold mb-2">Общие метрики</h3>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
          <div>
            <span className="text-gray-600">Всего листов:</span>
            <span className="ml-2 font-semibold">{state.layout.total_sheets}</span>
          </div>
          <div>
            <span className="text-gray-600">Общая площадь:</span>
            <span className="ml-2 font-semibold">{formatArea(state.layout.total_area)}</span>
          </div>
          <div>
            <span className="text-gray-600">Использовано:</span>
            <span className="ml-2 font-semibold">{formatArea(state.layout.used_area)}</span>
          </div>
          <div>
            <span className="text-gray-600">Отходы:</span>
            <span className="ml-2 font-semibold">{formatArea(state.layout.waste_area)}</span>
          </div>
        </div>
        <div className="mt-2">
          <span className="text-gray-600">Эффективность использования:</span>
          <span className="ml-2 font-semibold text-green-600">
            {formatPercent(state.layout.used_area, state.layout.total_area)}
          </span>
        </div>
      </div>
    </div>
  );
}
