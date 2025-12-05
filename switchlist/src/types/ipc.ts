export interface Layout {
  id: string;
  name: string;
  description?: string;
  created_at: string;
  updated_at: string;
}

export interface Train {
  id: string;
  name: string;
  type: string;
  car_ids: string[];
  created_at: string;
  updated_at: string;
}

export interface Car {
  id: string;
  number: string;
  type: string;
  owner: string;
  home: string;
  industry_id: string;
  cargo: string;
  note: string;
  created_at: string;
  updated_at: string;
}

export interface Industry {
  id: string;
  name: string;
  abbr: string;
  car_types: string[];
  avail_cars: number;
  created_at: string;
  updated_at: string;
}
