import React, { useEffect, useState } from 'react';
import { Box, Heading, VStack, HStack, Spinner } from '@chakra-ui/react';
import { useIpc } from '../hooks/useIpc';
import { toaster } from '../components/ui/toaster';
import { CreateTrainDialog } from '../components/dialogs/CreateTrainDialog';
import { TrainsTable, Train } from '../components/TrainsTable';

export const Trains: React.FC = () => {
  const [trains, setTrains] = useState<Train[]>([]);
  const [loading, setLoading] = useState(false);
  const ipc = useIpc();

  useEffect(() => {
    loadTrains();
  }, []);

  const loadTrains = async () => {
    try {
      setLoading(true);
      const result = await ipc.getTrains();
      setTrains(result || []);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to load trains';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleCreateTrain = async (name: string) => {
    try {
      setLoading(true);
      const newTrain = await ipc.createTrain(name);
      setTrains([...trains, newTrain]);
      toaster.create({ title: 'Success', description: 'Train created successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to create train';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteTrain = async (id: string) => {
    if (!window.confirm('Are you sure you want to delete this train?')) return;

    try {
      setLoading(true);
      await ipc.deleteTrain(id);
      setTrains(trains.filter((t) => t.id !== id));
      toaster.create({ title: 'Success', description: 'Train deleted successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to delete train';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleSelectTrain = (train: Train) => {
    toaster.create({ title: 'Info', description: `Opening train: ${train.name}`, type: 'info' });
    // TODO: Navigate to train detail view
  };

  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <HStack justify="space-between">
          <Heading size="lg">Trains</Heading>
          <CreateTrainDialog onTrainCreated={handleCreateTrain} />
        </HStack>

        {loading ? (
          <Box display="flex" justifyContent="center" p={8}>
            <Spinner />
          </Box>
        ) : (
          <TrainsTable
            trains={trains}
            onSelect={handleSelectTrain}
            onDelete={handleDeleteTrain}
            isLoading={loading}
          />
        )}
      </VStack>
    </Box>
  );
};

export default Trains;
