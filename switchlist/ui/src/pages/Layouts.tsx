import React, { useEffect } from 'react';
import { Box, Heading, VStack, HStack, Spinner } from '@chakra-ui/react';
import { useDispatch, useSelector } from 'react-redux';
import { RootState, AppDispatch } from '../store/store';
import { setLayouts, addLayout, deleteLayout, setLoading, setError } from '../store/layoutSlice';
import { useIpc } from '../hooks/useIpc';
import { toaster } from '../components/ui/toaster';
import { CreateLayoutDialog } from '../components/dialogs/CreateLayoutDialog';
import { LayoutsTable } from '../components/LayoutsTable';

export const Layouts: React.FC = () => {
  const dispatch = useDispatch<AppDispatch>();
  const { layouts, loading } = useSelector((state: RootState) => state.layout);
  const ipc = useIpc();

  useEffect(() => {
    loadLayouts();
  }, []);

  const loadLayouts = async () => {
    try {
      dispatch(setLoading(true));
      const result = await ipc.getLayouts();
      dispatch(setLayouts(result || []));
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to load layouts';
      dispatch(setError(errorMessage));
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      dispatch(setLoading(false));
    }
  };

  const handleCreateLayout = async (name: string) => {
    try {
      dispatch(setLoading(true));
      const newLayout = await ipc.createLayout(name, '');
      dispatch(addLayout(newLayout));
      toaster.create({ title: 'Success', description: 'Layout created successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to create layout';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      dispatch(setLoading(false));
    }
  };

  const handleDeleteLayout = async (id: string) => {
    if (!window.confirm('Are you sure you want to delete this layout?')) return;

    try {
      dispatch(setLoading(true));
      // Call delete through IPC when available
      dispatch(deleteLayout(id));
      toaster.create({ title: 'Success', description: 'Layout deleted successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to delete layout';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      dispatch(setLoading(false));
    }
  };

  const handleSelectLayout = (layout: any) => {
    toaster.create({ title: 'Info', description: `Opening layout: ${layout.name}`, type: 'info' });
    // TODO: Navigate to layout detail view
  };

  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <HStack justify="space-between">
          <Heading size="lg">Layouts</Heading>
          <CreateLayoutDialog onLayoutCreated={handleCreateLayout} />
        </HStack>

        {loading ? (
          <Box display="flex" justifyContent="center" p={8}>
            <Spinner />
          </Box>
        ) : (
          <LayoutsTable
            layouts={layouts}
            onSelect={handleSelectLayout}
            onDelete={handleDeleteLayout}
            isLoading={loading}
          />
        )}
      </VStack>
    </Box>
  );
};

export default Layouts;
