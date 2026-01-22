import React, { createContext, useContext, useReducer, ReactNode } from 'react';
import type { Material, CreateDetailDTO, JobSettings, LayoutResult, CostBreakdown } from '../types';

interface JobState {
  materials: Material[];
  selectedMaterial: Material | null;
  details: CreateDetailDTO[];
  settings: JobSettings;
  currentJobId: string | null;
  layout: LayoutResult | null;
  cost: CostBreakdown | null;
  loading: boolean;
  error: string | null;
}

type JobAction =
  | { type: 'SET_MATERIALS'; payload: Material[] }
  | { type: 'SELECT_MATERIAL'; payload: Material | null }
  | { type: 'ADD_DETAIL'; payload: CreateDetailDTO }
  | { type: 'REMOVE_DETAIL'; payload: number }
  | { type: 'UPDATE_DETAIL'; payload: { index: number; detail: CreateDetailDTO } }
  | { type: 'SET_SETTINGS'; payload: JobSettings }
  | { type: 'SET_JOB_ID'; payload: string | null }
  | { type: 'SET_LAYOUT'; payload: LayoutResult | null }
  | { type: 'SET_COST'; payload: CostBreakdown | null }
  | { type: 'SET_LOADING'; payload: boolean }
  | { type: 'SET_ERROR'; payload: string | null }
  | { type: 'RESET' };

const initialState: JobState = {
  materials: [],
  selectedMaterial: null,
  details: [],
  settings: {
    kerf: 3,
    allow_rotation: true,
    cutting_speed: 1000,
  },
  currentJobId: null,
  layout: null,
  cost: null,
  loading: false,
  error: null,
};

function jobReducer(state: JobState, action: JobAction): JobState {
  switch (action.type) {
    case 'SET_MATERIALS':
      return { ...state, materials: action.payload };
    case 'SELECT_MATERIAL':
      return { ...state, selectedMaterial: action.payload };
    case 'ADD_DETAIL':
      return { ...state, details: [...state.details, action.payload] };
    case 'REMOVE_DETAIL':
      return {
        ...state,
        details: state.details.filter((_, i) => i !== action.payload),
      };
    case 'UPDATE_DETAIL':
      return {
        ...state,
        details: state.details.map((d, i) =>
          i === action.payload.index ? action.payload.detail : d
        ),
      };
    case 'SET_SETTINGS':
      return { ...state, settings: action.payload };
    case 'SET_JOB_ID':
      return { ...state, currentJobId: action.payload };
    case 'SET_LAYOUT':
      return { ...state, layout: action.payload };
    case 'SET_COST':
      return { ...state, cost: action.payload };
    case 'SET_LOADING':
      return { ...state, loading: action.payload };
    case 'SET_ERROR':
      return { ...state, error: action.payload };
    case 'RESET':
      return {
        ...initialState,
        materials: state.materials, // Сохраняем материалы
      };
    default:
      return state;
  }
}

interface JobContextType {
  state: JobState;
  dispatch: React.Dispatch<JobAction>;
}

const JobContext = createContext<JobContextType | undefined>(undefined);

export function JobProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(jobReducer, initialState);

  return (
    <JobContext.Provider value={{ state, dispatch }}>
      {children}
    </JobContext.Provider>
  );
}

export function useJob() {
  const context = useContext(JobContext);
  if (context === undefined) {
    throw new Error('useJob must be used within a JobProvider');
  }
  return context;
}
