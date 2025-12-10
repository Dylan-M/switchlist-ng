import React, { useEffect, useState } from 'react';
import { Box, Heading, VStack, HStack, Spinner } from '@chakra-ui/react';
import { useIpc } from '../hooks/useIpc';
import { toaster } from '../components/ui/toaster';
import { CreateCarDialog } from '../components/dialogs/CreateCarDialog';
import { CarsTable, Car } from '../components/CarsTable';

export const Cars: React.FC = () => {
  const [cars, setCars] = useState<Car[]>([]);
  const [loading, setLoading] = useState(false);
  const ipc = useIpc();

  useEffect(() => {
    loadCars();
  }, []);

  const loadCars = async () => {
    try {
      setLoading(true);
      const result = await ipc.getCars();
      setCars(result || []);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to load cars';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleCreateCar = async (roadNumber: string, carType: string) => {
    try {
      setLoading(true);
      const newCar = await ipc.createCar(roadNumber, carType);
      setCars([...cars, newCar]);
      toaster.create({ title: 'Success', description: 'Car created successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to create car';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteCar = async (id: string) => {
    if (!window.confirm('Are you sure you want to delete this car?')) return;

    try {
      setLoading(true);
      await ipc.deleteCar(id);
      setCars(cars.filter((c) => c.id !== id));
      toaster.create({ title: 'Success', description: 'Car deleted successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to delete car';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleSelectCar = (car: Car) => {
    toaster.create({ title: 'Info', description: `Selected car: ${car.roadNumber}`, type: 'info' });
    // TODO: Navigate to car detail view
  };

  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <HStack justify="space-between">
          <Heading size="lg">Cars</Heading>
          <CreateCarDialog onCarCreated={handleCreateCar} />
        </HStack>

        {loading ? (
          <Box display="flex" justifyContent="center" p={8}>
            <Spinner />
          </Box>
        ) : (
          <CarsTable
            cars={cars}
            onSelect={handleSelectCar}
            onDelete={handleDeleteCar}
            isLoading={loading}
          />
        )}
      </VStack>
    </Box>
  );
};

export default Cars;
