import { BatteryCharging, BatteryFull, BatteryMedium } from "lucide-react";
import type { BatteryStatus } from "../lib/types";
import { Panel } from "./Panel";

interface BatteryPanelProps {
  battery: BatteryStatus;
  onRefresh: () => Promise<void>;
}

const iconForValue = (value: number) => {
  if (value > 80) return BatteryCharging;
  if (value > 40) return BatteryFull;
  return BatteryMedium;
};

export function BatteryPanel({ battery, onRefresh }: BatteryPanelProps) {
  const items = [
    { label: "Left bud", value: battery.left },
    { label: "Right bud", value: battery.right },
    { label: "Case", value: battery.case },
  ];

  return (
    <Panel title="Battery" eyebrow="Auto-refresh" actions={<button className="ghost-button" onClick={onRefresh}>Refresh</button>}>
      <div className="battery-grid">
        {items.map((item) => {
          const Icon = iconForValue(item.value);
          return (
            <div key={item.label} className="battery-card">
              <div className="icon-chip">
                <Icon size={18} />
              </div>
              <span>{item.label}</span>
              <strong>{item.value}%</strong>
            </div>
          );
        })}
      </div>
    </Panel>
  );
}
