export interface Layout {
  id: string;
  name: string;
  description: string;
}

export interface Train {
  id: string;
  name: string;
  layout_id: string;
}

export interface Car {
  id: string;
  reporting_mark: string;
  car_number: string;
  car_type: string;
}

export interface Industry {
  id: string;
  name: string;
  location: string;
}

export interface IPCCommand {
  getLayouts(): Promise<Layout[]>;
  createLayout(name: string, description: string): Promise<Layout>;
  getTrains(layoutId: string): Promise<Train[]>;
  createTrain(layoutId: string, name: string): Promise<Train>;
  getCars(layoutId: string): Promise<Car[]>;
  createCar(layoutId: string, reportingMark: string, carNumber: string, carType: string): Promise<Car>;
  getIndustries(layoutId: string): Promise<Industry[]>;
  assignCarsToTrain(trainId: string, carIds: string[]): Promise<string>;
  generateSwitchList(trainId: string): Promise<Uint8Array>;
}
