import {
  HandMetal,
  MousePointerClick,
  PlayCircle,
  ScrollText,
  SkipBack,
  SkipForward,
  Volume2,
} from "lucide-react";
import type { AppState, GestureAction, GestureType } from "../lib/types";
import { Panel } from "./Panel";

interface GesturePanelProps {
  state: AppState;
  onChange: (gesture: GestureType, action: GestureAction) => Promise<void>;
}

const actionLabels: Record<GestureAction, string> = {
  mouse_click: "Mouse click",
  scroll: "Scroll",
  media_play_pause: "Play / Pause",
  media_next: "Next track",
  media_previous: "Previous track",
  volume_toggle: "Volume toggle",
};

const actionIcons = {
  mouse_click: MousePointerClick,
  scroll: ScrollText,
  media_play_pause: PlayCircle,
  media_next: SkipForward,
  media_previous: SkipBack,
  volume_toggle: Volume2,
} satisfies Record<GestureAction, typeof MousePointerClick>;

const gestures: { key: GestureType; label: string }[] = [
  { key: "double_tap", label: "Double tap" },
  { key: "triple_tap", label: "Triple tap" },
  { key: "long_press", label: "Long press" },
];

export function GesturePanel({ state, onChange }: GesturePanelProps) {
  return (
    <Panel title="Gesture Mapping" eyebrow="Realtime detection">
      <div className="gesture-layout">
        <div className="gesture-list">
          {gestures.map((gesture) => (
            <label key={gesture.key} className="field">
              <span>{gesture.label}</span>
              <select value={state.gestureMappings[gesture.key]} onChange={(event) => onChange(gesture.key, event.target.value as GestureAction)}>
                {Object.entries(actionLabels).map(([value, label]) => (
                  <option key={value} value={value}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
          ))}
        </div>

        <div className="gesture-feed">
          {state.recentGestures.length === 0 ? (
            <div className="empty-state">
              <HandMetal size={18} />
              <span>Waiting for gesture activity</span>
            </div>
          ) : (
            state.recentGestures.map((entry) => {
              const mappedAction = state.gestureMappings[entry.gesture];
              const Icon = actionIcons[mappedAction];
              return (
                <div key={`${entry.gesture}-${entry.timestamp}`} className="gesture-event">
                  <div className="icon-chip">
                    <Icon size={16} />
                  </div>
                  <div>
                    <strong>{String(entry.gesture).replace(/_/g, " ")}</strong>
                    <p>{actionLabels[mappedAction]} via {entry.source}</p>
                  </div>
                  <time>{new Date(entry.timestamp).toLocaleTimeString()}</time>
                </div>
              );
            })
          )}
        </div>
      </div>
    </Panel>
  );
}
