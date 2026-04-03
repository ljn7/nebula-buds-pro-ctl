import { Bluetooth, Link2Off, PlugZap } from "lucide-react";
import type { AppState } from "../lib/types";
import { Panel } from "./Panel";
import { StatusPill } from "./StatusPill";

interface DevicePanelProps {
  state: AppState;
  onConnect: () => Promise<void>;
  onDisconnect: () => Promise<void>;
  onSelectDevice: (address: string) => Promise<void>;
  onSetAutoConnect: (enabled: boolean) => Promise<void>;
}

export function DevicePanel({
  state,
  onConnect,
  onDisconnect,
  onSelectDevice,
  onSetAutoConnect,
}: DevicePanelProps) {
  const { connection } = state;

  // selectedDevice now stores a MAC address (or "" for None)
  const selectedAddress = state.selectedDevice ?? "";

  // Look up the friendly name from the enumerated device list
  const selectedDevice = state.devices.find(
    (d) => d.address.toUpperCase() === selectedAddress.toUpperCase(),
  );
  const displayName = connection.connected
    ? connection.device
    : selectedDevice?.name ?? (selectedAddress || "No device selected");

  const displayAddress = connection.connected
    ? connection.address
    : selectedAddress || "Awaiting device selection";

  return (
    <Panel
      title="Device"
      eyebrow="RFCOMM transport"
      actions={
        <StatusPill
          active={connection.connected}
          label={connection.connected ? "Connected" : "Disconnected"}
        />
      }
    >
      <div className="device-shell">
        <div className="device-card">
          <div className="device-row">
            <div className="device-name-wrap">
              <div className="icon-chip">
                <Bluetooth size={18} />
              </div>
              <div>
                <h3>{displayName}</h3>
                <p>{displayAddress}</p>
              </div>
            </div>
            <button
              className="primary-button"
              onClick={connection.connected ? onDisconnect : onConnect}
              disabled={!selectedAddress && !connection.connected}
              title={!selectedAddress && !connection.connected ? "Select a device first" : undefined}
            >
              {connection.connected ? <Link2Off size={16} /> : <PlugZap size={16} />}
              {connection.connected ? "Disconnect" : "Connect"}
            </button>
          </div>

          <div className="meta-grid">
            <div>
              <span>RFCOMM channel</span>
              <strong>{connection.channel || "Auto"}</strong>
            </div>
            <div>
              <span>Last update</span>
              <strong>{new Date(connection.updatedAt || Date.now()).toLocaleTimeString()}</strong>
            </div>
            <div>
              <span>Status</span>
              <strong>{connection.connected ? "Live" : "Idle"}</strong>
            </div>
          </div>
        </div>

        <div className="field-grid">
          <label className="field">
            <span>Bluetooth device</span>
            <select
              value={selectedAddress}
              onChange={(event) => onSelectDevice(event.target.value)}
            >
              {/* Default "None" — shown when nothing is selected or BT is off */}
              <option value="">— None —</option>
              {state.devices.map((device) => (
                <option key={device.address} value={device.address}>
                  {device.name} ({device.address})
                </option>
              ))}
            </select>
          </label>

          <label className="toggle-field">
            <span>Auto-connect on startup</span>
            <input
              type="checkbox"
              checked={state.autoConnect}
              onChange={(event) => onSetAutoConnect(event.target.checked)}
            />
          </label>
        </div>

        {state.devices.length === 0 && (
          <p style={{ fontSize: "0.75rem", opacity: 0.6, margin: "0.5rem 0 0" }}>
            No Bluetooth devices found. Make sure your earbuds are paired in Windows settings.
          </p>
        )}
      </div>
    </Panel>
  );
}
