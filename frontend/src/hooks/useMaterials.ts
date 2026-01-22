import { useEffect } from 'react';
import { useJob } from '../context/JobContext';
import { api } from '../services/api';

export function useMaterials() {
  const { state, dispatch } = useJob();

  useEffect(() => {
    async function loadMaterials() {
      try {
        dispatch({ type: 'SET_LOADING', payload: true });
        dispatch({ type: 'SET_ERROR', payload: null });
        const materials = await api.getMaterials();
        dispatch({ type: 'SET_MATERIALS', payload: materials });
      } catch (error) {
        dispatch({
          type: 'SET_ERROR',
          payload: error instanceof Error ? error.message : 'Failed to load materials',
        });
      } finally {
        dispatch({ type: 'SET_LOADING', payload: false });
      }
    }

    if (state.materials.length === 0) {
      loadMaterials();
    }
  }, [dispatch, state.materials.length]);

  return {
    materials: state.materials,
    loading: state.loading,
    error: state.error,
  };
}
