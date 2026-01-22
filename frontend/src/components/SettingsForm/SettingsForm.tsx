import { useJob } from '../../context/JobContext';

export function SettingsForm() {
  const { state, dispatch } = useJob();
  const { settings } = state;

  const updateSetting = <K extends keyof typeof settings>(
    key: K,
    value: typeof settings[K]
  ) => {
    dispatch({
      type: 'SET_SETTINGS',
      payload: { ...settings, [key]: value },
    });
  };

  return (
    <div className="card">
      <h2 className="text-xl font-semibold mb-4">Настройки расчета</h2>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Ширина реза (kerf), мм *
          </label>
          <input
            type="number"
            value={settings.kerf}
            onChange={(e) => updateSetting('kerf', parseFloat(e.target.value) || 0)}
            className="input-field"
            min="0"
            step="0.1"
          />
          <p className="mt-1 text-xs text-gray-500">
            Ширина реза между деталями
          </p>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Скорость резки, мм/мин *
          </label>
          <input
            type="number"
            value={settings.cutting_speed}
            onChange={(e) => updateSetting('cutting_speed', parseFloat(e.target.value) || 0)}
            className="input-field"
            min="1"
            step="100"
          />
          <p className="mt-1 text-xs text-gray-500">
            Используется для расчета времени резки
          </p>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Разрешить поворот деталей
          </label>
          <div className="mt-2">
            <label className="inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                checked={settings.allow_rotation}
                onChange={(e) => updateSetting('allow_rotation', e.target.checked)}
                className="w-5 h-5 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
              />
              <span className="ml-2 text-sm text-gray-700">
                Разрешить автоматический поворот деталей для оптимизации раскроя
              </span>
            </label>
          </div>
        </div>
      </div>

      <div className="mt-4 p-3 bg-gray-50 rounded-lg">
        <p className="text-xs text-gray-600">
          <strong>Подсказка:</strong> Нажмите "Сбросить к умолчаниям" чтобы вернуть стандартные значения.
        </p>
        <button
          onClick={() =>
            dispatch({
              type: 'SET_SETTINGS',
              payload: {
                kerf: 3,
                allow_rotation: true,
                cutting_speed: 1000,
              },
            })
          }
          className="btn-secondary mt-2 text-sm"
        >
          Сбросить к умолчаниям
        </button>
      </div>
    </div>
  );
}
