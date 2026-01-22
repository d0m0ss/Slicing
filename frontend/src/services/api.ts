import axios from 'axios';
import type {
  Material,
  CreateJobRequest,
  LayoutResult,
  CostBreakdown,
} from '../types';

// В production используем относительный путь (nginx проксирует)
// В development используем переменную окружения или localhost
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 
  (import.meta.env.DEV ? 'http://localhost:8093/api/v1' : '/api/v1');

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const api = {
  /**
   * Получить список всех материалов
   */
  getMaterials: async (): Promise<Material[]> => {
    const response = await apiClient.get<Material[]>('/materials');
    return response.data;
  },

  /**
   * Создать задачу раскроя
   */
  createJob: async (data: CreateJobRequest): Promise<{ job_id: string }> => {
    const response = await apiClient.post<{ job_id: string }>('/jobs', data);
    return response.data;
  },

  /**
   * Запустить расчет раскроя для задачи
   */
  runJob: async (jobId: string): Promise<{ status: string; result: LayoutResult }> => {
    const response = await apiClient.post<{ status: string; result: LayoutResult }>(
      `/jobs/${jobId}/run`
    );
    return response.data;
  },

  /**
   * Получить результат раскроя для задачи
   */
  getResult: async (jobId: string): Promise<LayoutResult> => {
    const response = await apiClient.get<LayoutResult>(`/jobs/${jobId}/result`);
    return response.data;
  },

  /**
   * Рассчитать стоимость для задачи
   */
  calculateCost: async (jobId: string): Promise<CostBreakdown> => {
    const response = await apiClient.post<CostBreakdown>(`/jobs/${jobId}/cost`);
    return response.data;
  },
};

export default api;
