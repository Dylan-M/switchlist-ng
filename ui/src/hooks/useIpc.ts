import { apiClient } from '../services/api';
import type { Layout, Train, Car, Industry } from "../types/ipc";

export function useIpc() {
  const getLayouts = async (): Promise<Layout[]> => {
    return await apiClient.getLayouts();
  };

  const createLayout = async (name: string, description: string): Promise<Layout> => {
    return await apiClient.createLayout(name, description);
  };

  const getTrains = async (layoutId?: string): Promise<Train[]> => {
    return await apiClient.getTrains(layoutId);
  };

  const createTrain = async (name: string, layoutId?: string): Promise<Train> => {
    return await apiClient.createTrain(name, layoutId);
  };

  const deleteTrain = async (trainId: string): Promise<void> => {
    return await apiClient.deleteTrain(trainId);
  };

  const getCars = async (layoutId?: string): Promise<Car[]> => {
    return await apiClient.getCars(layoutId);
  };

  const createCar = async (roadNumber: string, carType: string, layoutId?: string): Promise<Car> => {
    return await apiClient.createCar(roadNumber, carType, layoutId);
  };

  const deleteCar = async (carId: string): Promise<void> => {
    return await apiClient.deleteCar(carId);
  };

  const getIndustries = async (layoutId?: string): Promise<Industry[]> => {
    return await apiClient.getIndustries(layoutId);
  };

  const createIndustry = async (name: string, carType: string, layoutId?: string): Promise<Industry> => {
    return await apiClient.createIndustry(name, carType, layoutId);
  };

  const deleteIndustry = async (industryId: string): Promise<void> => {
    return await apiClient.deleteIndustry(industryId);
  };

  const assignCarsToTrain = async (trainId: string, carIds: string[]): Promise<string> => {
    return await apiClient.assignCarsToTrain(trainId, carIds);
  };

  const generateSwitchListNG = async (trainId: string): Promise<Uint8Array> => {
    return await apiClient.generateSwitchList(trainId);
  };

  return {
    getLayouts,
    createLayout,
    getTrains,
    createTrain,
    deleteTrain,
    getCars,
    createCar,
    deleteCar,
    getIndustries,
    createIndustry,
    deleteIndustry,
    assignCarsToTrain,
    generateSwitchListNG,
  };
}

