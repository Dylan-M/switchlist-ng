import axios, { AxiosInstance } from 'axios';
import type { Layout, Train, Car, Industry } from '../types/ipc';

const API_BASE_URL = 'http://localhost:7713/api';

class ApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: API_BASE_URL,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Add traceparent header generation for OTel trace context propagation
    this.client.interceptors.request.use((config) => {
      // Generate a simple trace ID if not already present
      const traceId = this.generateTraceId();
      const spanId = this.generateSpanId();
      config.headers['traceparent'] = `00-${traceId}-${spanId}-01`;
      return config;
    });
  }

  private generateTraceId(): string {
    // Generate 32 hex characters
    return Array.from({ length: 32 }, () =>
      Math.floor(Math.random() * 16).toString(16)
    ).join('');
  }

  private generateSpanId(): string {
    // Generate 16 hex characters
    return Array.from({ length: 16 }, () =>
      Math.floor(Math.random() * 16).toString(16)
    ).join('');
  }

  // Layouts
  async getLayouts(): Promise<Layout[]> {
    const response = await this.client.get('/layouts');
    return response.data || [];
  }

  async createLayout(name: string, description: string): Promise<Layout> {
    const response = await this.client.post('/layouts/create', {
      name,
      description,
    });
    return response.data;
  }

  // Trains
  async getTrains(layoutId?: string): Promise<Train[]> {
    if (layoutId) {
      const response = await this.client.get('/trains', {
        params: { layout_id: layoutId },
      });
      return response.data || [];
    }
    const response = await this.client.get('/trains');
    return response.data || [];
  }

  async createTrain(name: string, layoutId?: string): Promise<Train> {
    const response = await this.client.post('/trains/create', {
      layout_id: layoutId || '',
      name,
    });
    return response.data;
  }

  async deleteTrain(trainId: string): Promise<void> {
    await this.client.delete(`/trains/${trainId}`);
  }

  // Cars
  async getCars(layoutId?: string): Promise<Car[]> {
    if (layoutId) {
      const response = await this.client.get('/cars', {
        params: { layout_id: layoutId },
      });
      return response.data || [];
    }
    const response = await this.client.get('/cars');
    return response.data || [];
  }

  async createCar(
    roadNumber: string,
    carType: string,
    layoutId?: string
  ): Promise<Car> {
    const response = await this.client.post('/cars/create', {
      layout_id: layoutId || '',
      number: roadNumber,
      type: carType,
    });
    return response.data;
  }

  async deleteCar(carId: string): Promise<void> {
    await this.client.delete(`/cars/${carId}`);
  }

  // Industries
  async getIndustries(layoutId?: string): Promise<Industry[]> {
    if (layoutId) {
      const response = await this.client.get('/industries', {
        params: { layout_id: layoutId },
      });
      return response.data || [];
    }
    const response = await this.client.get('/industries');
    return response.data || [];
  }

  async createIndustry(
    name: string,
    carType: string,
    layoutId?: string
  ): Promise<Industry> {
    const response = await this.client.post('/industries/create', {
      layout_id: layoutId || '',
      name,
      car_type: carType,
    });
    return response.data;
  }

  async deleteIndustry(industryId: string): Promise<void> {
    await this.client.delete(`/industries/${industryId}`);
  }

  // Assignment
  async assignCarsToTrain(trainId: string, carIds: string[]): Promise<string> {
    const response = await this.client.post('/assign-cars', {
      train_id: trainId,
      car_ids: carIds,
    });
    return response.data;
  }

  async generateSwitchList(trainId: string): Promise<Uint8Array> {
    const response = await this.client.post(
      '/generate-switch-list',
      { train_id: trainId },
      { responseType: 'arraybuffer' }
    );
    return new Uint8Array(response.data);
  }
}

export const apiClient = new ApiClient();
