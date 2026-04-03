export type ANCMode = "anc_on" | "transparency" | "anc_off";
export type GestureType = "double_tap" | "triple_tap" | "long_press";
export type GestureAction =
  | "mouse_click"
  | "scroll"
  | "media_play_pause"
  | "media_next"
  | "media_previous"
  | "volume_toggle";

export interface ConnectionState {
  connected: boolean;
  device: string;
  address: string;
  channel: number;
  lastError: string;
  updatedAt: string;
}

export interface BatteryStatus {
  left: number;
  right: number;
  case: number;
  updatedAt: string;
}

export interface DeviceOption {
  name: string;
  address: string;
}

export interface LogEntry {
  id: string;
  direction: string;
  hex: string;
  summary: string;
  timestamp: string;
}

export interface GestureEvent {
  gesture: GestureType;
  action: string;
  source: string;
  timestamp: string;
}

export interface AppState {
  connection: ConnectionState;
  battery: BatteryStatus;
  ancMode: ANCMode;
  debugMode: boolean;
  autoConnect: boolean;
  selectedDevice: string;
  devices: DeviceOption[];
  gestureMappings: Record<GestureType, GestureAction>;
  logs: LogEntry[];
  recentGestures: GestureEvent[];
}
