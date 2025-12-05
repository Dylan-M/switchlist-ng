import React from 'react';
import {
  Box,
  Button,
  HStack,
  Text,
  Table,
} from '@chakra-ui/react';

export interface Train {
  id: string;
  name: string;
  createdAt?: string;
}

interface TrainsTableProps {
  trains: Train[];
  onSelect: (train: Train) => void;
  onDelete: (id: string) => void;
  isLoading: boolean;
}

export const TrainsTable: React.FC<TrainsTableProps> = ({
  trains,
  onSelect,
  onDelete,
  isLoading,
}) => {
  if (trains.length === 0) {
    return (
      <Box bg="white" p={8} borderRadius="lg" textAlign="center">
        <Text color="gray.500" fontSize="lg">
          No trains yet. Create one to get started.
        </Text>
      </Box>
    );
  }

  return (
    <Box bg="white" borderRadius="lg" overflow="hidden" boxShadow="sm">
      <Table.Root striped variant="outline">
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeader>Name</Table.ColumnHeader>
            <Table.ColumnHeader>Created</Table.ColumnHeader>
            <Table.ColumnHeader textAlign="right">Actions</Table.ColumnHeader>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {trains.map((train) => (
            <Table.Row key={train.id}>
              <Table.Cell>{train.name}</Table.Cell>
              <Table.Cell fontSize="0.875rem" color="gray.600">
                {train.createdAt
                  ? new Date(train.createdAt).toLocaleDateString()
                  : 'Unknown'}
              </Table.Cell>
              <Table.Cell textAlign="right">
                <HStack gap={2} justify="flex-end">
                  <Button
                    size="sm"
                    colorPalette="blue"
                    variant="ghost"
                    onClick={() => onSelect(train)}
                    disabled={isLoading}
                  >
                    Open
                  </Button>
                  <Button
                    size="sm"
                    colorPalette="red"
                    variant="ghost"
                    onClick={() => onDelete(train.id)}
                    disabled={isLoading}
                  >
                    Delete
                  </Button>
                </HStack>
              </Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
      </Table.Root>
    </Box>
  );
};

export default TrainsTable;
