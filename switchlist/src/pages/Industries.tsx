import React, { useEffect, useState } from 'react';
import { Box, Heading, VStack, HStack, Spinner } from '@chakra-ui/react';
import { useIpc } from '../hooks/useIpc';
import { toaster } from '../components/ui/toaster';
import { CreateIndustryDialog } from '../components/dialogs/CreateIndustryDialog';
import { IndustriesTable, Industry } from '../components/IndustriesTable';

export const Industries: React.FC = () => {
  const [industries, setIndustries] = useState<Industry[]>([]);
  const [loading, setLoading] = useState(false);
  const ipc = useIpc();

  useEffect(() => {
    loadIndustries();
  }, []);

  const loadIndustries = async () => {
    try {
      setLoading(true);
      const result = await ipc.getIndustries();
      setIndustries(result || []);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to load industries';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleCreateIndustry = async (name: string, carType: string) => {
    try {
      setLoading(true);
      const newIndustry = await ipc.createIndustry(name, carType);
      setIndustries([...industries, newIndustry]);
      toaster.create({ title: 'Success', description: 'Industry created successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to create industry';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteIndustry = async (id: string) => {
    if (!window.confirm('Are you sure you want to delete this industry?')) return;

    try {
      setLoading(true);
      await ipc.deleteIndustry(id);
      setIndustries(industries.filter((ind) => ind.id !== id));
      toaster.create({ title: 'Success', description: 'Industry deleted successfully', type: 'success' });
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to delete industry';
      toaster.create({ title: 'Error', description: errorMessage, type: 'error' });
    } finally {
      setLoading(false);
    }
  };

  const handleSelectIndustry = (industry: Industry) => {
    toaster.create({ title: 'Info', description: `Selected industry: ${industry.name}`, type: 'info' });
    // TODO: Navigate to industry detail view
  };

  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <HStack justify="space-between">
          <Heading size="lg">Industries</Heading>
          <CreateIndustryDialog onIndustryCreated={handleCreateIndustry} />
        </HStack>

        {loading ? (
          <Box display="flex" justifyContent="center" p={8}>
            <Spinner />
          </Box>
        ) : (
          <IndustriesTable
            industries={industries}
            onSelect={handleSelectIndustry}
            onDelete={handleDeleteIndustry}
            isLoading={loading}
          />
        )}
      </VStack>
    </Box>
  );
};

export default Industries;
