import { invoke } from "@tauri-apps/api/core";
import type { Layout, Train, Car, Industry } from "../types/ipc";

export function useIpc() {
  const getLayouts = async (): Promise<Layout[]> => {
    return await invoke("get_layouts");
  };

  const createLayout = async (name: string, description: string): Promise<Layout> => {
    return await invoke("create_layout", { name, description });
  };

  const getTrains = async (layoutId?: string): Promise<Train[]> => {
    if (layoutId) {
      return await invoke("get_trains", { layout_id: layoutId });
    }
    return await invoke("get_all_trains");
  };

  const createTrain = async (name: string, layoutId?: string): Promise<Train> => {
    return await invoke("create_train", { layout_id: layoutId || "", name });
  };

  const deleteTrain = async (trainId: string): Promise<void> => {
    return await invoke("delete_train", { train_id: trainId });
  };

  const getCars = async (layoutId?: string): Promise<Car[]> => {
    if (layoutId) {
      return await invoke("get_cars", { layout_id: layoutId });
    }
    return await invoke("get_all_cars");
  };

  const createCar = async (roadNumber: string, carType: string, layoutId?: string): Promise<Car> => {
    return await invoke("create_car", {
      layout_id: layoutId || "",
      reporting_mark: roadNumber,
      car_number: roadNumber,
      car_type: carType,
    });
  };

  const deleteCar = async (carId: string): Promise<void> => {
    return await invoke("delete_car", { car_id: carId });
  };

  const getIndustries = async (layoutId?: string): Promise<Industry[]> => {
    if (layoutId) {
      return await invoke("get_industries", { layout_id: layoutId });
    }
    return await invoke("get_all_industries");
  };

  const createIndustry = async (name: string, carType: string, layoutId?: string): Promise<Industry> => {
    return await invoke("create_industry", { layout_id: layoutId || "", name, car_type: carType });
  };

  const deleteIndustry = async (industryId: string): Promise<void> => {
    return await invoke("delete_industry", { industry_id: industryId });
  };

  const assignCarsToTrain = async (trainId: string, carIds: string[]): Promise<string> => {
    return await invoke("assign_cars_to_train", { train_id: trainId, car_ids: carIds });
  };

  const generateSwitchList-NG = async (trainId: string): Promise<Uint8Array> => {
    return await invoke("generate_switch_list", { train_id: trainId });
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
    generateSwitchList-NG,
  };
}
