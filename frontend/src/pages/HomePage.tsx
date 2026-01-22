import { useState } from 'react';
import { useJob } from '../context/JobContext';
import { api } from '../services/api';
import { MaterialSelector } from '../components/MaterialSelector/MaterialSelector';
import { DetailForm } from '../components/DetailForm/DetailForm';
import { SettingsForm } from '../components/SettingsForm/SettingsForm';
import { LayoutVisualization } from '../components/LayoutVisualization/LayoutVisualization';
import { CostModal } from '../components/CostModal/CostModal';

export function HomePage() {
  const { state, dispatch } = useJob();
  const [isCostModalOpen, setIsCostModalOpen] = useState(false);
  const [isCalculating, setIsCalculating] = useState(false);

  const canCalculate =
    state.selectedMaterial !== null &&
    state.details.length > 0 &&
    !isCalculating;

  const handleCalculate = async () => {
    if (!canCalculate) return;

    try {
      setIsCalculating(true);
      dispatch({ type: 'SET_ERROR', payload: null });
      dispatch({ type: 'SET_LOADING', payload: true });

      // 1. Создать задачу
      const { job_id } = await api.createJob({
        material_id: state.selectedMaterial!.id,
        settings: state.settings,
        details: state.details,
      });

      dispatch({ type: 'SET_JOB_ID', payload: job_id });

      // 2. Запустить расчет
      const { result } = await api.runJob(job_id);
      dispatch({ type: 'SET_LAYOUT', payload: result });
      dispatch({ type: 'SET_LOADING', payload: false });
    } catch (error) {
      dispatch({
        type: 'SET_ERROR',
        payload: error instanceof Error ? error.message : 'Ошибка при расчете раскроя',
      });
      dispatch({ type: 'SET_LOADING', payload: false });
    } finally {
      setIsCalculating(false);
    }
  };

  const handleCalculateCost = async () => {
    if (!state.currentJobId) return;

    try {
      dispatch({ type: 'SET_LOADING', payload: true });
      const cost = await api.calculateCost(state.currentJobId);
      dispatch({ type: 'SET_COST', payload: cost });
      setIsCostModalOpen(true);
    } catch (error) {
      dispatch({
        type: 'SET_ERROR',
        payload: error instanceof Error ? error.message : 'Ошибка при расчете стоимости',
      });
    } finally {
      dispatch({ type: 'SET_LOADING', payload: false });
    }
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <header className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">Раскрой листового материала</h1>
          <p className="mt-2 text-gray-600">
            Автоматический расчет раскроя с визуализацией и расчетом стоимости
          </p>
        </header>

        {/* Ошибки */}
        {state.error && (
          <div className="mb-6 bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-lg">
            <div className="flex items-center">
              <svg className="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 20 20">
                <path
                  fillRule="evenodd"
                  d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
                  clipRule="evenodd"
                />
              </svg>
              {state.error}
            </div>
          </div>
        )}

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
          {/* Левая колонка - Формы */}
          <div className="lg:col-span-2 space-y-6">
            <MaterialSelector />
            <DetailForm />
            <SettingsForm />
          </div>

          {/* Правая колонка - Кнопки действий */}
          <div className="lg:col-span-1">
            <div className="card sticky top-4">
              <h2 className="text-xl font-semibold mb-4">Действия</h2>
              <div className="space-y-4">
                <button
                  onClick={handleCalculate}
                  disabled={!canCalculate}
                  className="btn-primary w-full py-3 text-lg"
                >
                  {isCalculating ? (
                    <span className="flex items-center justify-center">
                      <svg
                        className="animate-spin -ml-1 mr-3 h-5 w-5 text-white"
                        xmlns="http://www.w3.org/2000/svg"
                        fill="none"
                        viewBox="0 0 24 24"
                      >
                        <circle
                          className="opacity-25"
                          cx="12"
                          cy="12"
                          r="10"
                          stroke="currentColor"
                          strokeWidth="4"
                        ></circle>
                        <path
                          className="opacity-75"
                          fill="currentColor"
                          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                        ></path>
                      </svg>
                      Расчет выполняется...
                    </span>
                  ) : (
                    'Рассчитать раскрой'
                  )}
                </button>

                {state.layout && (
                  <button
                    onClick={handleCalculateCost}
                    disabled={state.loading}
                    className="btn-secondary w-full py-3 text-lg"
                  >
                    Рассчитать стоимость
                  </button>
                )}

                <button
                  onClick={() => dispatch({ type: 'RESET' })}
                  className="btn-secondary w-full py-2"
                >
                  Сбросить форму
                </button>
              </div>

              {!canCalculate && !isCalculating && (
                <div className="mt-4 p-3 bg-yellow-50 border border-yellow-200 rounded-lg">
                  <p className="text-sm text-yellow-800">
                    {!state.selectedMaterial && 'Выберите материал. '}
                    {state.details.length === 0 && 'Добавьте хотя бы одну деталь.'}
                  </p>
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Результаты */}
        {state.layout && <LayoutVisualization />}
      </div>

      {/* Модальное окно стоимости */}
      <CostModal
        isOpen={isCostModalOpen}
        onClose={() => setIsCostModalOpen(false)}
      />
    </div>
  );
}
