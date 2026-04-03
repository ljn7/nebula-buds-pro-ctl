import type {
  ANCMode,
  AppState,
  BatteryStatus,
  ConnectionState,
  DeviceOption,
  GestureAction,
  GestureType,
} from "./types";

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetBluetoothDevices: () => Promise<DeviceOption[]>;
          GetDevices: () => Promise<DeviceOption[]>;
          GetConnectionState: () => Promise<ConnectionState>;
          GetBatteryState: () => Promise<BatteryStatus>;
          GetANCMode: () => Promise<string>;
          Connect: () => Promise<void>;
          Disconnect: () => Promise<void>;
          ToggleDebug: (enabled: boolean) => Promise<void>;
          SetANCMode: (mode: ANCMode) => Promise<void>;
          RefreshBattery: () => Promise<void>;
          ScanChannels: () => Promise<number[]>;
          SendRawHex: (value: string) => Promise<void>;
          UpdateGestureMapping: (gesture: GestureType, action: GestureAction) => Promise<void>;
          SelectDevice: (address: string) => Promise<void>;
          SetAutoConnect: (enabled: boolean) => Promise<void>;
        };
      };
    };
  }
}

export const defaultState: AppState = {
  connection: {
    connected: false,
    device: "OnePlus Buds Pro 3",
    address: "40:72:18:BB:E4:70",
    channel: 0,
    lastError: "",
    updatedAt: new Date().toISOString(),
  },
  battery: { left: 0, right: 0, case: 0, updatedAt: new Date().toISOString() },
  ancMode: "transparency",
  debugMode: true,
  autoConnect: false,
  selectedDevice: "",
  devices: [{ name: "OnePlus Buds Pro 3", address: "40:72:18:BB:E4:70" }],
  gestureMappings: {
    double_tap: "media_play_pause",
    triple_tap: "media_next",
    long_press: "mouse_click",
  },
  logs: [],
  recentGestures: [],
};

const app = () => window.go?.main?.App;

export const bridge = {
  /** Live Windows BT enumeration — returns [] when BT is off or unavailable. */
  getBluetoothDevices: async (): Promise<DeviceOption[]> => (await app()?.GetBluetoothDevices()) ?? [],
  getDevices: async (): Promise<DeviceOption[]> => (await app()?.GetDevices()) ?? defaultState.devices,
  getConnectionState: async (): Promise<ConnectionState> =>
    (await app()?.GetConnectionState()) ?? defaultState.connection,
  getBatteryState: async (): Promise<BatteryStatus> => (await app()?.GetBatteryState()) ?? defaultState.battery,
  getANCMode: async (): Promise<ANCMode> => ((await app()?.GetANCMode()) as ANCMode) ?? defaultState.ancMode,
  connect: async () => app()?.Connect(),
  disconnect: async () => app()?.Disconnect(),
  toggleDebug: async (enabled: boolean) => app()?.ToggleDebug(enabled),
  setANCMode: async (mode: ANCMode) => app()?.SetANCMode(mode),
  refreshBattery: async () => app()?.RefreshBattery(),
  scanChannels: async () => (await app()?.ScanChannels()) ?? [],
  sendRawHex: async (value: string) => app()?.SendRawHex(value),
  updateGestureMapping: async (gesture: GestureType, action: GestureAction) =>
    app()?.UpdateGestureMapping(gesture, action),
  selectDevice: async (address: string) => app()?.SelectDevice(address),
  setAutoConnect: async (enabled: boolean) => app()?.SetAutoConnect(enabled),
};
