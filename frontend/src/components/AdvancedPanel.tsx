import { Search, SendHorizonal } from "lucide-react";
import { useEffect, useState } from "react";
import { Panel } from "./Panel";

interface AdvancedPanelProps {
  channels: number[];
  onSendRaw: (value: string) => Promise<void>;
  onScanChannels: () => Promise<number[]>;
}

const RAW_COMMAND_STORAGE_KEY = "nebula-buds.advanced-raw-command";

export function AdvancedPanel({ channels, onSendRaw, onScanChannels }: AdvancedPanelProps) {
  const [rawValue, setRawValue] = useState(() => {
    if (typeof window === "undefined") return "A1 01 02";
    return window.localStorage.getItem(RAW_COMMAND_STORAGE_KEY) || "A1 01 02";
  });

  useEffect(() => {
    if (typeof window === "undefined") return;
    window.localStorage.setItem(RAW_COMMAND_STORAGE_KEY, rawValue);
  }, [rawValue]);

  const handleSend = async () => {
    await onSendRaw(rawValue);
  };

  return (
    <Panel title="Advanced" eyebrow="Manual transport controls">
      <div className="advanced-layout">
        <div className="field">
          <span>Raw hex command</span>
          <div className="inline-action">
            <input value={rawValue} onChange={(event) => setRawValue(event.target.value)} placeholder="A1 01 02" />
            <button className="primary-button" onClick={handleSend}>
              <SendHorizonal size={16} />
              Send
            </button>
          </div>
        </div>

        <div className="scanner-card">
          <button className="ghost-button" onClick={onScanChannels}>
            <Search size={16} />
            Scan RFCOMM channels
          </button>
          <div className="channel-list">
            {channels.length === 0 ? <span>No scan results yet</span> : channels.map((value) => <span key={value}>{value}</span>)}
          </div>
        </div>
      </div>
    </Panel>
  );
}
