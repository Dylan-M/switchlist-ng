import React from 'react';
import {
  Box,
  Button,
  HStack,
  Text,
  Table,
} from '@chakra-ui/react';

export interface Car {
  id: string;
  roadNumber?: string;
  reporting_mark?: string;
  car_number?: string;
  carType?: string;
  car_type?: string;
  createdAt?: string;
}

interface CarsTableProps {
  cars: Car[];
  onSelect: (car: Car) => void;
  onDelete: (id: string) => void;
  isLoading: boolean;
}

export const CarsTable: React.FC<CarsTableProps> = ({
  cars,
  onSelect,
  onDelete,
  isLoading,
}) => {
  if (cars.length === 0) {
    return (
      <Box bg="white" p={8} borderRadius="lg" textAlign="center">
        <Text color="gray.500" fontSize="lg">
          No cars yet. Create one to get started.
        </Text>
      </Box>
    );
  }

  return (
    <Box bg="white" borderRadius="lg" overflow="hidden" boxShadow="sm">
      <Table.Root striped variant="outline">
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeader>Road Number</Table.ColumnHeader>
            <Table.ColumnHeader>Type</Table.ColumnHeader>
            <Table.ColumnHeader>Created</Table.ColumnHeader>
            <Table.ColumnHeader textAlign="right">Actions</Table.ColumnHeader>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {cars.map((car) => {
            const roadNum = car.roadNumber || car.reporting_mark || car.car_number || 'Unknown';
            const carType = car.carType || car.car_type || 'Unknown';
            return (
              <Table.Row key={car.id}>
                <Table.Cell fontWeight="500">{roadNum}</Table.Cell>
                <Table.Cell>{carType}</Table.Cell>
                <Table.Cell fontSize="0.875rem" color="gray.600">
                  {car.createdAt
                    ? new Date(car.createdAt).toLocaleDateString()
                    : 'Unknown'}
                </Table.Cell>
                <Table.Cell textAlign="right">
                  <HStack gap={2} justify="flex-end">
                    <Button
                      size="sm"
                      colorPalette="blue"
                      variant="ghost"
                      onClick={() => onSelect(car)}
                      disabled={isLoading}
                    >
                      Open
                    </Button>
                    <Button
                      size="sm"
                      colorPalette="red"
                      variant="ghost"
                      onClick={() => onDelete(car.id)}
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

export default CarsTable;
