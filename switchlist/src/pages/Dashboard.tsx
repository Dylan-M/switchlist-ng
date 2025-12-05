import React, { useEffect } from 'react';
import { Box, Heading, VStack, Text, Button, HStack } from '@chakra-ui/react';
import { useDispatch, useSelector } from 'react-redux';
import { RootState, AppDispatch } from '../store/store';
import { setLayouts, setLoading, setError } from '../store/layoutSlice';
import { useIpc } from '../hooks/useIpc';

export const Dashboard: React.FC = () => {
  const dispatch = useDispatch<AppDispatch>();
  const { layouts } = useSelector((state: RootState) => state.layout);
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
    } finally {
      dispatch(setLoading(false));
    }
  };

  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <Box>
          <Heading size="lg" mb={2}>
            Welcome to SwitchList
          </Heading>
          <Text color="gray.600">
            Manage your model railroad layouts, trains, and cars with ease.
          </Text>
        </Box>

        <Box
          bg="white"
          p={6}
          borderRadius="lg"
          boxShadow="sm"
          borderLeft="4px"
          borderColor="blue.500"
        >
          <Heading size="md" mb={4}>
            Quick Stats
          </Heading>
          <HStack gap={8}>
            <VStack align="flex-start">
              <Text fontWeight="bold" fontSize="2xl">
                {layouts.length}
              </Text>
              <Text color="gray.600" fontSize="sm">
                Layouts
              </Text>
            </VStack>
            <VStack align="flex-start">
              <Text fontWeight="bold" fontSize="2xl">
                0
              </Text>
              <Text color="gray.600" fontSize="sm">
                Trains
              </Text>
            </VStack>
            <VStack align="flex-start">
              <Text fontWeight="bold" fontSize="2xl">
                0
              </Text>
              <Text color="gray.600" fontSize="sm">
                Cars
              </Text>
            </VStack>
          </HStack>
        </Box>

        <Box>
          <Button colorScheme="blue" size="lg" onClick={() => {}}>
            Create New Layout
          </Button>
        </Box>
      </VStack>
    </Box>
  );
};

export default Dashboard;
