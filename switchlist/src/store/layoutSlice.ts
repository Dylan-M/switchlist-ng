import { createSlice, PayloadAction } from '@reduxjs/toolkit';

export interface Layout {
  id: string;
  name: string;
  industries?: string[];
  createdAt?: string;
  updatedAt?: string;
}

interface LayoutState {
  layouts: Layout[];
  currentLayout: Layout | null;
  loading: boolean;
  error: string | null;
}

const initialState: LayoutState = {
  layouts: [],
  currentLayout: null,
  loading: false,
  error: null,
};

export const layoutSlice = createSlice({
  name: 'layout',
  initialState,
  reducers: {
    setLayouts: (state, action: PayloadAction<Layout[]>) => {
      state.layouts = action.payload;
    },
    setCurrentLayout: (state, action: PayloadAction<Layout | null>) => {
      state.currentLayout = action.payload;
    },
    addLayout: (state, action: PayloadAction<Layout>) => {
      state.layouts.push(action.payload);
    },
    updateLayout: (state, action: PayloadAction<Layout>) => {
      const index = state.layouts.findIndex(l => l.id === action.payload.id);
      if (index >= 0) {
        state.layouts[index] = action.payload;
      }
    },
    deleteLayout: (state, action: PayloadAction<string>) => {
      state.layouts = state.layouts.filter(l => l.id !== action.payload);
    },
    setLoading: (state, action: PayloadAction<boolean>) => {
      state.loading = action.payload;
    },
    setError: (state, action: PayloadAction<string | null>) => {
      state.error = action.payload;
    },
  },
});

export const {
  setLayouts,
  setCurrentLayout,
  addLayout,
  updateLayout,
  deleteLayout,
  setLoading,
  setError,
} = layoutSlice.actions;

export default layoutSlice.reducer;
