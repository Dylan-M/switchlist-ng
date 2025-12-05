import React from 'react';
import { Box, Heading, VStack, Button, HStack } from '@chakra-ui/react';

export const Layouts: React.FC = () => {
  return (
    <Box p={8}>
      <VStack gap={6} align="stretch">
        <HStack justify="space-between">
          <Heading size="lg">Layouts</Heading>
          <Button colorScheme="blue" onClick={() => {}}>
            Create Layout
          </Button>
        </HStack>

        <Box bg="white" p={6} borderRadius="lg" boxShadow="sm" minHeight="300px">
          <Heading size="md" mb={4}>
            No layouts yet
          </Heading>
        </Box>
      </VStack>
    </Box>
  );
};

export default Layouts;
