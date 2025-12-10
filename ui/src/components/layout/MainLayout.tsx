import React from 'react';
import {
  Box,
  Flex,
  VStack,
  HStack,
  Text,
  Button,
} from '@chakra-ui/react';
import { useNavigate, useLocation } from 'react-router-dom';

interface NavItem {
  label: string;
  path: string;
}

const navItems: NavItem[] = [
  { label: 'Dashboard', path: '/' },
  { label: 'Layouts', path: '/layouts' },
  { label: 'Trains', path: '/trains' },
  { label: 'Cars', path: '/cars' },
  { label: 'Industries', path: '/industries' },
];

interface MainLayoutProps {
  children: React.ReactNode;
}

export const MainLayout: React.FC<MainLayoutProps> = ({ children }) => {
  const navigate = useNavigate();
  const location = useLocation();

  return (
    <Flex height="100vh" bg="gray.50">
      {/* Sidebar */}
      <Box
        width="250px"
        bg="white"
        borderRight="1px"
        borderColor="gray.200"
        display="flex"
        flexDirection="column"
      >
        {/* Header */}
        <VStack gap={4} p={6} align="stretch">
          <Text fontSize="2xl" fontWeight="bold" color="blue.600">
            SwitchList-NG
          </Text>
          <Text fontSize="sm" color="gray.500">
            Cross-Platform Edition
          </Text>
        </VStack>

        <Box height="1px" bg="gray.200" />

        {/* Navigation */}
        <VStack gap={2} p={4} flex={1} align="stretch">
          {navItems.map((item) => (
            <Button
              key={item.path}
              onClick={() => navigate(item.path)}
              variant={location.pathname === item.path ? 'solid' : 'ghost'}
              colorScheme={location.pathname === item.path ? 'blue' : 'gray'}
              justifyContent="flex-start"
              width="full"
              size="md"
            >
              {item.label}
            </Button>
          ))}
        </VStack>

        <Box height="1px" bg="gray.200" />

        {/* Footer */}
        <VStack gap={3} p={4} align="stretch">
          <Button
            as="a"
            href={`${window.location.protocol}//${window.location.host}/api`}
            target="_blank"
            rel="noopener noreferrer"
            variant="outline"
            colorScheme="blue"
            size="sm"
            fontSize="xs"
          >
            API Documentation
          </Button>
          <Text fontSize="xs" color="gray.500" textAlign="center">
            v1.0.0
          </Text>
        </VStack>
      </Box>

      {/* Main Content */}
      <Box flex={1} overflow="auto" bg="gray.50">
        {children}
      </Box>
    </Flex>
  );
};

export default MainLayout;
