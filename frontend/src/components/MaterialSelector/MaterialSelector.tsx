import { useMaterials } from '../../hooks/useMaterials';
import { useJob } from '../../context/JobContext';
import type { Material } from '../../types';

export function MaterialSelector() {
  const { materials, loading, error } = useMaterials();
  const { state, dispatch } = useJob();

  const handleSelect = (material: Material) => {
    dispatch({ type: 'SELECT_MATERIAL', payload: material });
  };

  if (loading) {
    return (
      <div className="card">
        <h2 className="text-xl font-semibold mb-4">Выбор материала</h2>
        <div className="text-center py-4">
          <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
          <p className="mt-2 text-gray-600">Загрузка материалов...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card">
        <h2 className="text-xl font-semibold mb-4">Выбор материала</h2>
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          Ошибка загрузки материалов: {error}
        </div>
      </div>
    );
  }

  return (
    <div className="card">
      <h2 className="text-xl font-semibold mb-4">Выбор материала</h2>
      <div className="space-y-2">
        {materials.map((material) => (
          <label
            key={material.id}
            className={`block p-4 border-2 rounded-lg cursor-pointer transition-colors ${
              state.selectedMaterial?.id === material.id
                ? 'border-blue-600 bg-blue-50'
                : 'border-gray-200 hover:border-gray-300'
            }`}
          >
            <input
              type="radio"
              name="material"
              value={material.id}
              checked={state.selectedMaterial?.id === material.id}
              onChange={() => handleSelect(material)}
              className="sr-only"
            />
            <div className="flex items-center justify-between">
              <div>
                <div className="font-medium text-gray-900">
                  {material.name.replace(/_/g, ' ').replace(/\b\w/g, (l) => l.toUpperCase())}
                </div>
                <div className="text-sm text-gray-600 mt-1">
                  Размер: {material.sheet_length} × {material.sheet_width} мм
                  {material.thickness && `, Толщина: ${material.thickness} мм`}
                  {material.step_height && `, Шаг: ${material.step_height} мм`}
                </div>
                <div className="text-sm text-gray-500 mt-1">
                  Цена за лист: {material.price_per_sheet.toFixed(2)} ₽
                </div>
              </div>
              {state.selectedMaterial?.id === material.id && (
                <div className="text-blue-600">
                  <svg className="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                    <path
                      fillRule="evenodd"
                      d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
                      clipRule="evenodd"
                    />
                  </svg>
                </div>
              )}
            </div>
          </label>
        ))}
      </div>
      {state.selectedMaterial && (
        <div className="mt-4 p-3 bg-blue-50 border border-blue-200 rounded-lg">
          <p className="text-sm text-blue-800">
            Выбран: <strong>{state.selectedMaterial.name.replace(/_/g, ' ')}</strong>
          </p>
        </div>
      )}
    </div>
  );
}
