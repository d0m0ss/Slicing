import { useState } from 'react';
import { useJob } from '../../context/JobContext';
import type { CreateDetailDTO } from '../../types';

export function DetailForm() {
  const { state, dispatch } = useJob();
  const [length, setLength] = useState('');
  const [width, setWidth] = useState('');
  const [qty, setQty] = useState('1');
  const [errors, setErrors] = useState<{ length?: string; width?: string; qty?: string }>({});

  const validate = (): boolean => {
    const newErrors: typeof errors = {};
    const len = parseInt(length);
    const wid = parseInt(width);
    const quantity = parseInt(qty);

    if (!length || len <= 0) {
      newErrors.length = 'Длина должна быть больше 0';
    }
    if (!width || wid <= 0) {
      newErrors.width = 'Ширина должна быть больше 0';
    }
    if (!qty || quantity <= 0) {
      newErrors.qty = 'Количество должно быть больше 0';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleAdd = () => {
    if (!validate()) return;

    const detail: CreateDetailDTO = {
      length: parseInt(length),
      width: parseInt(width),
      qty: parseInt(qty),
    };

    dispatch({ type: 'ADD_DETAIL', payload: detail });
    setLength('');
    setWidth('');
    setQty('1');
    setErrors({});
  };

  const handleRemove = (index: number) => {
    dispatch({ type: 'REMOVE_DETAIL', payload: index });
  };

  return (
    <div className="card">
      <h2 className="text-xl font-semibold mb-4">Детали для раскроя</h2>

      {/* Форма добавления */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Длина (мм) *
          </label>
          <input
            type="number"
            value={length}
            onChange={(e) => setLength(e.target.value)}
            className={`input-field ${errors.length ? 'border-red-500' : ''}`}
            placeholder="1000"
            min="1"
          />
          {errors.length && (
            <p className="mt-1 text-sm text-red-600">{errors.length}</p>
          )}
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Ширина (мм) *
          </label>
          <input
            type="number"
            value={width}
            onChange={(e) => setWidth(e.target.value)}
            className={`input-field ${errors.width ? 'border-red-500' : ''}`}
            placeholder="500"
            min="1"
          />
          {errors.width && (
            <p className="mt-1 text-sm text-red-600">{errors.width}</p>
          )}
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Количество *
          </label>
          <input
            type="number"
            value={qty}
            onChange={(e) => setQty(e.target.value)}
            className={`input-field ${errors.qty ? 'border-red-500' : ''}`}
            placeholder="1"
            min="1"
          />
          {errors.qty && (
            <p className="mt-1 text-sm text-red-600">{errors.qty}</p>
          )}
        </div>
        <div className="flex items-end">
          <button
            onClick={handleAdd}
            className="btn-primary w-full"
            disabled={!length || !width || !qty}
          >
            Добавить
          </button>
        </div>
      </div>

      {/* Список деталей */}
      {state.details.length === 0 ? (
        <div className="text-center py-8 text-gray-500">
          Нет добавленных деталей. Добавьте детали для расчета.
        </div>
      ) : (
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Длина (мм)
                </th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Ширина (мм)
                </th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Количество
                </th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Действия
                </th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {state.details.map((detail, index) => (
                <tr key={index}>
                  <td className="px-4 py-3 whitespace-nowrap text-sm text-gray-900">
                    {detail.length}
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap text-sm text-gray-900">
                    {detail.width}
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap text-sm text-gray-900">
                    {detail.qty}
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap text-sm">
                    <button
                      onClick={() => handleRemove(index)}
                      className="text-red-600 hover:text-red-800"
                      title="Удалить"
                    >
                      <svg
                        className="w-5 h-5"
                        fill="none"
                        stroke="currentColor"
                        viewBox="0 0 24 24"
                      >
                        <path
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          strokeWidth={2}
                          d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                        />
                      </svg>
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
