import React from 'react';
import { Box, Heading, VStack, Button, HStack } from '@chakra-ui/react';

export const Trains: React.FC = () => {
  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <HStack justify="space-between">
          <Heading size="lg">Trains</Heading>
          <Button colorScheme="blue" onClick={() => {}}>
            Create Train
          </Button>
        </HStack>

        <Box bg="white" p={6} borderRadius="lg" boxShadow="sm" minHeight="300px">
          <Heading size="md" mb={4}>
            No trains yet
          </Heading>
        </Box>
      </VStack>
    </Box>
  );
};

export default Trains;
