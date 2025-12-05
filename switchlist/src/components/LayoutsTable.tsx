import React from 'react';
import {
  Box,
  Button,
  HStack,
  Text,
  Table,
} from '@chakra-ui/react';
import { Layout } from '../store/layoutSlice';

interface LayoutsTableProps {
  layouts: Layout[];
  onSelect: (layout: Layout) => void;
  onDelete: (id: string) => void;
  isLoading: boolean;
}

export const LayoutsTable: React.FC<LayoutsTableProps> = ({
  layouts,
  onSelect,
  onDelete,
  isLoading,
}) => {
  if (layouts.length === 0) {
    return (
      <Box bg="white" p={8} borderRadius="lg" textAlign="center">
        <Text color="gray.500" fontSize="lg">
          No layouts yet. Create one to get started.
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
          {layouts.map((layout) => (
            <Table.Row key={layout.id}>
              <Table.Cell>{layout.name}</Table.Cell>
              <Table.Cell fontSize="0.875rem" color="gray.600">
                {layout.createdAt
                  ? new Date(layout.createdAt).toLocaleDateString()
                  : 'Unknown'}
              </Table.Cell>
              <Table.Cell textAlign="right">
                <HStack gap={2} justify="flex-end">
                  <Button
                    size="sm"
                    colorPalette="blue"
                    variant="ghost"
                    onClick={() => onSelect(layout)}
                    disabled={isLoading}
                  >
                    Open
                  </Button>
                  <Button
                    size="sm"
                    colorPalette="red"
                    variant="ghost"
                    onClick={() => onDelete(layout.id)}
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

export default LayoutsTable;
