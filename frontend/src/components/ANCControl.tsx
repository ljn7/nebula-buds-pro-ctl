import { VolumeX, Waves, Wind } from "lucide-react";
import type { ANCMode } from "../lib/types";
import { Panel } from "./Panel";

interface ANCControlProps {
  value: ANCMode;
  onChange: (mode: ANCMode) => Promise<void>;
}

const options: { value: ANCMode; label: string; icon: typeof Waves }[] = [
  { value: "anc_on", label: "ANC On", icon: Waves },
  { value: "transparency", label: "Transparency", icon: Wind },
  { value: "anc_off", label: "ANC Off", icon: VolumeX },
];

export function ANCControl({ value, onChange }: ANCControlProps) {
  return (
    <Panel title="Noise Control" eyebrow="Binary command bridge">
      <div className="segmented-grid">
        {options.map((option) => {
          const Icon = option.icon;
          return (
            <button
              key={option.value}
              className={`segmented-card ${value === option.value ? "active" : ""}`}
              onClick={() => onChange(option.value)}
            >
              <Icon size={18} />
              <span>{option.label}</span>
            </button>
          );
        })}
      </div>
    </Panel>
  );
}
