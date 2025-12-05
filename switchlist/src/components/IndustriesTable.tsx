import React from 'react';
import {
  Box,
  Button,
  HStack,
  Text,
  Table,
} from '@chakra-ui/react';

export interface Industry {
  id: string;
  name: string;
  carType?: string;
  car_type?: string;
  location?: string;
  createdAt?: string;
}

interface IndustriesTableProps {
  industries: Industry[];
  onSelect: (industry: Industry) => void;
  onDelete: (id: string) => void;
  isLoading: boolean;
}

export const IndustriesTable: React.FC<IndustriesTableProps> = ({
  industries,
  onSelect,
  onDelete,
  isLoading,
}) => {
  if (industries.length === 0) {
    return (
      <Box bg="white" p={8} borderRadius="lg" textAlign="center">
        <Text color="gray.500" fontSize="lg">
          No industries yet. Create one to get started.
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
            <Table.ColumnHeader>Car Type</Table.ColumnHeader>
            <Table.ColumnHeader>Created</Table.ColumnHeader>
            <Table.ColumnHeader textAlign="right">Actions</Table.ColumnHeader>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {industries.map((industry) => {
            const carType = industry.carType || industry.car_type || 'Any';
            return (
              <Table.Row key={industry.id}>
                <Table.Cell fontWeight="500">{industry.name}</Table.Cell>
                <Table.Cell>{carType}</Table.Cell>
                <Table.Cell fontSize="0.875rem" color="gray.600">
                  {industry.createdAt
                    ? new Date(industry.createdAt).toLocaleDateString()
                    : 'Unknown'}
                </Table.Cell>
                <Table.Cell textAlign="right">
                  <HStack gap={2} justify="flex-end">
                    <Button
                      size="sm"
                      colorPalette="blue"
                      variant="ghost"
                      onClick={() => onSelect(industry)}
                      disabled={isLoading}
                    >
                      Open
                    </Button>
                    <Button
                      size="sm"
                      colorPalette="red"
                      variant="ghost"
                      onClick={() => onDelete(industry.id)}
                      disabled={isLoading}
                    >
                      Delete
                    </Button>
                  </HStack>
                </Table.Cell>
              </Table.Row>
            );
          })}
        </Table.Body>
      </Table.Root>
    </Box>
  );
};

export default IndustriesTable;
