import { useEffect, useRef, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { bridge, defaultState } from "../lib/bridge";
import type {
  ANCMode,
  AppState,
  BatteryStatus,
  ConnectionState,
  GestureAction,
  GestureEvent,
  GestureType,
  LogEntry,
} from "../lib/types";

// Mirror the Go service topic constants
const EV = {
  BATTERY:    "device:battery",
  CONNECTION: "device:connection",
  ANC:        "device:anc",
  LOG:        "device:log",
  GESTURE:    "device:gesture",
  NOTIFY:     "device:notify",
  CHANNELS:   "device:channels",
} as const;

const UI_STATE_STORAGE_KEY = "nebula-buds.ui-state";

type PersistedUIState = Pick<
  AppState,
  "ancMode" | "debugMode" | "autoConnect" | "selectedDevice" | "gestureMappings"
>;

const loadPersistedUIState = (): PersistedUIState | null => {
  if (typeof window === "undefined") return null;

  try {
    const raw = window.localStorage.getItem(UI_STATE_STORAGE_KEY);
    if (!raw) return null;

    const parsed = JSON.parse(raw) as Partial<PersistedUIState>;
    return {
      ancMode: parsed.ancMode ?? defaultState.ancMode,
      debugMode: parsed.debugMode ?? defaultState.debugMode,
      autoConnect: parsed.autoConnect ?? defaultState.autoConnect,
      selectedDevice: parsed.selectedDevice ?? defaultState.selectedDevice,
      gestureMappings: {
        ...defaultState.gestureMappings,
        ...parsed.gestureMappings,
      },
    };
  } catch {
    return null;
  }
};

export function useDesktopState() {
  const [state, setState]           = useState<AppState>(() => {
    const persisted = loadPersistedUIState();
    if (!persisted) return defaultState;

    return {
      ...defaultState,
      ...persisted,
      gestureMappings: persisted.gestureMappings,
    };
  });
  const [channels, setChannels]     = useState<number[]>([]);
  const [notification, setNotification] = useState<{ title: string; body: string } | null>(null);

  const notifyTimer   = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const hasAutoSelected = useRef(false);

  // ── helpers ──────────────────────────────────────────────────────────────

  const showNotification = (title: string, body: string) => {
    clearTimeout(notifyTimer.current);
    setNotification({ title, body });
    notifyTimer.current = setTimeout(() => setNotification(null), 4500);
  };

  const refreshSlices = async (silent = false) => {
    try {
      const [connection, battery, ancMode] = await Promise.all([
        bridge.getConnectionState(),
        bridge.getBatteryState(),
        bridge.getANCMode(),
      ]);
      setState((c) => ({
        ...c,
        connection,
        battery:
          battery.left > 0 || battery.right > 0 || battery.case > 0 ? battery : c.battery,
        ancMode,
      }));
    } catch (err) {
      if (!silent) {
        showNotification(
          "Refresh failed",
          err instanceof Error ? err.message : String(err),
        );
      }
    }
  };

  // ── bootstrap: one-time fetch for initial state + device enumeration ─────

  const bootstrap = async () => {
    try {
      const [btDevices, connection, battery, ancMode] = await Promise.all([
        bridge.getBluetoothDevices(),
        bridge.getConnectionState(),
        bridge.getBatteryState(),
        bridge.getANCMode(),
      ]);

      let autoAddress: string | undefined;
      if (!hasAutoSelected.current) {
        hasAutoSelected.current = true;
        const persistedAddress = state.selectedDevice;
        const persistedDevice = persistedAddress
          ? btDevices.find((d) => d.address.toUpperCase() === persistedAddress.toUpperCase())
          : undefined;

        if (persistedDevice) {
          autoAddress = persistedDevice.address;
          bridge.selectDevice(persistedDevice.address).catch(console.error);
        } else {
          const onePlus = btDevices.find((d) =>
            d.name.toLowerCase().includes("oneplus"),
          );
          if (onePlus) {
            autoAddress = onePlus.address;
            // Persist selection to backend so Connect() uses the right MAC
            bridge.selectDevice(onePlus.address).catch(console.error);
          }
        }
      }

      setState((cur) => ({
        ...cur,
        devices:        btDevices.length > 0 ? btDevices : cur.devices,
        connection,
        battery,
        ancMode,
        selectedDevice: autoAddress ?? cur.selectedDevice,
      }));
    } catch (err) {
      console.error("[bootstrap]", err);
      showNotification(
        "Startup failed",
        err instanceof Error ? err.message : String(err),
      );
    }
  };

  // ── event wiring (Wails pushes these from Go on every state change) ───────

  useEffect(() => {
    void bootstrap();

    const off: Array<() => void> = [];

    off.push(
      EventsOn(EV.BATTERY, (battery: BatteryStatus) =>
        setState((c) => ({ ...c, battery })),
      ),
    );

    off.push(
      EventsOn(EV.CONNECTION, (connection: ConnectionState) =>
        setState((c) => ({ ...c, connection })),
      ),
    );

    off.push(
      EventsOn(EV.ANC, (ancMode: ANCMode) =>
        setState((c) => ({ ...c, ancMode })),
      ),
    );

    off.push(
      EventsOn(EV.LOG, (entry: LogEntry) =>
        setState((c) => ({
          ...c,
          logs: [entry, ...c.logs].slice(0, 120),
        })),
      ),
    );

    off.push(
      EventsOn(EV.GESTURE, (evt: GestureEvent) =>
        setState((c) => ({
          ...c,
          recentGestures: [evt, ...c.recentGestures].slice(0, 12),
        })),
      ),
    );

    off.push(
      EventsOn(EV.NOTIFY, (msg: { title: string; body: string }) =>
        showNotification(msg.title, msg.body),
      ),
    );

    off.push(
      EventsOn(EV.CHANNELS, (chs: number[]) => setChannels(chs)),
    );

    return () => {
      off.forEach((fn) => fn());
      clearTimeout(notifyTimer.current);
    };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const interval = setInterval(() => {
      void refreshSlices(true);
    }, 4000);
    return () => clearInterval(interval);
  }, []);

  useEffect(() => {
    if (typeof window === "undefined") return;

    const persistedState: PersistedUIState = {
      ancMode: state.ancMode,
      debugMode: state.debugMode,
      autoConnect: state.autoConnect,
      selectedDevice: state.selectedDevice,
      gestureMappings: state.gestureMappings,
    };

    window.localStorage.setItem(UI_STATE_STORAGE_KEY, JSON.stringify(persistedState));
  }, [
    state.ancMode,
    state.autoConnect,
    state.debugMode,
    state.gestureMappings,
    state.selectedDevice,
  ]);

  // ── actions: fire-and-forget; state arrives via events ───────────────────

  const connect = async () => {
    try {
      await bridge.connect();
      await refreshSlices(true);
    } catch (err) {
      showNotification("Connect failed", err instanceof Error ? err.message : String(err));
    }
  };

  const disconnect = async () => {
    try {
      await bridge.disconnect();
      await refreshSlices(true);
    } catch (err) {
      showNotification("Disconnect failed", err instanceof Error ? err.message : String(err));
    }
  };

  const setANCMode = async (mode: ANCMode) => {
    setState((c) => ({ ...c, ancMode: mode })); // optimistic — event corrects if needed
    try {
      await bridge.setANCMode(mode);
    } catch (err) {
      showNotification("ANC change failed", err instanceof Error ? err.message : String(err));
      // Roll back to actual backend value
      const actual = await bridge.getANCMode().catch(() => mode);
      setState((c) => ({ ...c, ancMode: actual as ANCMode }));
    }
  };

  const refreshBattery = async () => {
    try {
      await bridge.refreshBattery();
      // Battery event arrives via EV.BATTERY; no manual setState needed
    } catch (err) {
      showNotification("Battery refresh failed", err instanceof Error ? err.message : String(err));
    }
  };

  const scanChannels = async () => {
    try {
      const result = await bridge.scanChannels();
      setChannels(result); // also arrives via EV.CHANNELS
      return result;
    } catch (err) {
      showNotification("Channel scan failed", err instanceof Error ? err.message : String(err));
      return [] as number[];
    }
  };

  const updateGesture = async (gesture: GestureType, action: GestureAction) => {
    setState((c) => ({
      ...c,
      gestureMappings: { ...c.gestureMappings, [gesture]: action },
    }));
    bridge.updateGestureMapping(gesture, action).catch(console.error);
  };

  const selectDevice = async (address: string) => {
    setState((c) => ({
      ...c,
      selectedDevice: address,
      connection: { ...c.connection, address: address || c.connection.address },
    }));
    bridge.selectDevice(address).catch(console.error);
  };

  const setAutoConnect = async (enabled: boolean) => {
    setState((c) => ({ ...c, autoConnect: enabled }));
    bridge.setAutoConnect(enabled).catch(console.error);
  };

  const toggleDebug = async (enabled: boolean) => {
    setState((c) => ({ ...c, debugMode: enabled }));
    bridge.toggleDebug(enabled).catch(console.error);
  };

  return {
    state,
    channels,
    notification,
    actions: {
      connect,
      disconnect,
      toggleDebug,
      setANCMode,
      refreshBattery,
      scanChannels,
      sendRawHex:    bridge.sendRawHex,
      updateGesture,
      selectDevice,
      setAutoConnect,
      rescan:        bootstrap, // manual re-enumeration + state refresh
      refreshSlices,
    },
  };
}
