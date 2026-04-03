import { Bug, Hexagon, Radio } from "lucide-react";
import type { LogEntry } from "../lib/types";
import { Panel } from "./Panel";

interface LogsPanelProps {
  logs: LogEntry[];
  debugMode: boolean;
  onToggleDebug: (enabled: boolean) => Promise<void>;
}

export function LogsPanel({ logs, debugMode, onToggleDebug }: LogsPanelProps) {
  return (
    <Panel
      className="logs-panel"
      title="Live Logs"
      eyebrow="RX / TX packet monitor"
      actions={
        <label className="toggle-field compact">
          <Bug size={16} />
          <span>Debug</span>
          <input type="checkbox" checked={debugMode} onChange={(event) => onToggleDebug(event.target.checked)} />
        </label>
      }
    >
      <div className="logs-list">
        {logs.length === 0 ? (
          <div className="empty-state">
            <Hexagon size={18} />
            <span>No packets captured yet</span>
          </div>
        ) : (
          logs.map((entry) => (
            <div key={entry.id} className="log-row">
              <div className={`direction-tag ${entry.direction}`}>
                <Radio size={12} />
                {entry.direction.toUpperCase()}
              </div>
              <div className="log-body">
                <strong>{entry.summary}</strong>
                <code>{entry.hex}</code>
              </div>
              <time>{new Date(entry.timestamp).toLocaleTimeString()}</time>
            </div>
          ))
        )}
      </div>
    </Panel>
  );
}
