import { invoke } from "@tauri-apps/api/core";
import type { Layout, Train, Car, Industry } from "../types/ipc";

export function useIpc() {
  const getLayouts = async (): Promise<Layout[]> => {
    return await invoke("get_layouts");
  };

  const createLayout = async (name: string, description: string): Promise<Layout> => {
    return await invoke("create_layout", { name, description });
  };

  const getTrains = async (layoutId: string): Promise<Train[]> => {
    return await invoke("get_trains", { layout_id: layoutId });
  };

  const createTrain = async (layoutId: string, name: string): Promise<Train> => {
    return await invoke("create_train", { layout_id: layoutId, name });
  };

  const getCars = async (layoutId: string): Promise<Car[]> => {
    return await invoke("get_cars", { layout_id: layoutId });
  };

  const createCar = async (
    layoutId: string,
    reportingMark: string,
    carNumber: string,
    carType: string
  ): Promise<Car> => {
    return await invoke("create_car", {
      layout_id: layoutId,
      reporting_mark: reportingMark,
      car_number: carNumber,
      car_type: carType,
    });
  };

  const getIndustries = async (layoutId: string): Promise<Industry[]> => {
    return await invoke("get_industries", { layout_id: layoutId });
  };

  const assignCarsToTrain = async (trainId: string, carIds: string[]): Promise<string> => {
    return await invoke("assign_cars_to_train", { train_id: trainId, car_ids: carIds });
  };

  const generateSwitchList = async (trainId: string): Promise<Uint8Array> => {
    return await invoke("generate_switch_list", { train_id: trainId });
  };

  return {
    getLayouts,
    createLayout,
    getTrains,
    createTrain,
    getCars,
    createCar,
    getIndustries,
    assignCarsToTrain,
    generateSwitchList,
  };
}
