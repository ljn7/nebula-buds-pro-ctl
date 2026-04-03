import { GripVertical } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { ANCControl } from "./components/ANCControl";
import { AdvancedPanel } from "./components/AdvancedPanel";
import { BatteryPanel } from "./components/BatteryPanel";
import { DevicePanel } from "./components/DevicePanel";
import { GesturePanel } from "./components/GesturePanel";
import { LogsPanel } from "./components/LogsPanel";
import { useDesktopState } from "./hooks/useDesktopState";

const DESKTOP_PANEL_ORDER_KEY = "nebula-buds.desktop-panel-order";
const DEFAULT_DESKTOP_PANEL_ORDER = ["device", "battery", "anc", "gesture", "logs", "advanced"] as const;

type DesktopPanelId = (typeof DEFAULT_DESKTOP_PANEL_ORDER)[number];

function MainPage({ state, actions }: Pick<ReturnType<typeof useDesktopState>, "state" | "actions">) {
  return (
    <>
      <DevicePanel
        state={state}
        onConnect={actions.connect}
        onDisconnect={actions.disconnect}
        onSelectDevice={actions.selectDevice}
        onSetAutoConnect={actions.setAutoConnect}
      />
      <BatteryPanel battery={state.battery} onRefresh={actions.refreshBattery} />
      <ANCControl value={state.ancMode} onChange={actions.setANCMode} />
    </>
  );
}

function AutomationPage({ state, actions }: Pick<ReturnType<typeof useDesktopState>, "state" | "actions">) {
  return (
    <>
      <GesturePanel state={state} onChange={actions.updateGesture} />
      <AdvancedPanel channels={[]} onSendRaw={actions.sendRawHex} onScanChannels={actions.scanChannels} />
    </>
  );
}

function DiagnosticsPage({
  state,
  channels,
  actions,
}: Pick<ReturnType<typeof useDesktopState>, "state" | "channels" | "actions">) {
  return (
    <>
      <LogsPanel logs={state.logs} debugMode={state.debugMode} onToggleDebug={actions.toggleDebug} />
      <AdvancedPanel channels={channels} onSendRaw={actions.sendRawHex} onScanChannels={actions.scanChannels} />
    </>
  );
}

export default function App() {
  const { state, channels, notification, actions } = useDesktopState();
  const [desktopPanelOrder, setDesktopPanelOrder] = useState<DesktopPanelId[]>(() => [...DEFAULT_DESKTOP_PANEL_ORDER]);
  const [draggingPanel, setDraggingPanel] = useState<DesktopPanelId | null>(null);

  useEffect(() => {
    if (typeof window === "undefined") return;

    const storedValue = window.localStorage.getItem(DESKTOP_PANEL_ORDER_KEY);
    if (!storedValue) return;

    try {
      const parsed = JSON.parse(storedValue);
      if (!Array.isArray(parsed)) return;

      const validIds = new Set(DEFAULT_DESKTOP_PANEL_ORDER);
      const cleaned = parsed.filter((item): item is DesktopPanelId => typeof item === "string" && validIds.has(item as DesktopPanelId));
      const missing = DEFAULT_DESKTOP_PANEL_ORDER.filter((item) => !cleaned.includes(item));

      if (cleaned.length) {
        setDesktopPanelOrder([...cleaned, ...missing]);
      }
    } catch {
      // Ignore invalid persisted layout.
    }
  }, []);

  useEffect(() => {
    if (typeof window === "undefined") return;
    window.localStorage.setItem(DESKTOP_PANEL_ORDER_KEY, JSON.stringify(desktopPanelOrder));
  }, [desktopPanelOrder]);

  const desktopPanels: Record<DesktopPanelId, ReactNode> = {
    device: (
      <DevicePanel
        state={state}
        onConnect={actions.connect}
        onDisconnect={actions.disconnect}
        onSelectDevice={actions.selectDevice}
        onSetAutoConnect={actions.setAutoConnect}
      />
    ),
    battery: <BatteryPanel battery={state.battery} onRefresh={actions.refreshBattery} />,
    anc: <ANCControl value={state.ancMode} onChange={actions.setANCMode} />,
    gesture: <GesturePanel state={state} onChange={actions.updateGesture} />,
    logs: <LogsPanel logs={state.logs} debugMode={state.debugMode} onToggleDebug={actions.toggleDebug} />,
    advanced: <AdvancedPanel channels={channels} onSendRaw={actions.sendRawHex} onScanChannels={actions.scanChannels} />,
  };

  const desktopPanelTitles: Record<DesktopPanelId, string> = {
    device: "Device",
    battery: "Battery",
    anc: "Noise Control",
    gesture: "Gesture Mapping",
    logs: "Live Logs",
    advanced: "Advanced",
  };

  const moveDesktopPanel = (sourceId: DesktopPanelId, targetId: DesktopPanelId) => {
    if (sourceId === targetId) return;

    setDesktopPanelOrder((current) => {
      const next = [...current];
      const fromIndex = next.indexOf(sourceId);
      const toIndex = next.indexOf(targetId);

      if (fromIndex === -1 || toIndex === -1) return current;

      const [moved] = next.splice(fromIndex, 1);
      next.splice(toIndex, 0, moved);
      return next;
    });
  };

  return (
    <main className="app-shell">
      <div className="ambient ambient-left" />
      <div className="ambient ambient-right" />

      <header className="hero">
        <div>
          <p className="hero-kicker">Real-time · RFCOMM bridge</p>
          <h1>
            Nebula Buds <span>{state.connection.connected ? "live" : "idle"}</span>
          </h1>
          <p className="hero-copy">
            Battery, connection, ANC and gesture events stream from the Go backend automatically.
          </p>
        </div>

        <div className="hero-badge">
          <button className="ghost-button" onClick={actions.rescan}>
            Rescan devices
          </button>
        </div>
      </header>

      <section className="dashboard-grid desktop-grid">
        {desktopPanelOrder.map((panelId) => (
          <div
            key={panelId}
            className={`dashboard-item ${panelId === "logs" ? "logs-panel" : ""} ${draggingPanel === panelId ? "dragging" : ""}`.trim()}
            draggable
            onDragStart={(event) => {
              event.dataTransfer.effectAllowed = "move";
              event.dataTransfer.setData("text/plain", panelId);
              setDraggingPanel(panelId);
            }}
            onDragEnd={() => setDraggingPanel(null)}
            onDragOver={(event) => event.preventDefault()}
            onDrop={(event) => {
              event.preventDefault();
              const sourceId = event.dataTransfer.getData("text/plain") as DesktopPanelId;
              moveDesktopPanel(sourceId, panelId);
              setDraggingPanel(null);
            }}
          >
            <button
              type="button"
              className="drag-handle"
              aria-label={`Drag ${desktopPanelTitles[panelId]} panel`}
              title={`Drag ${desktopPanelTitles[panelId]}`}
            >
              <GripVertical size={16} />
              <span>{desktopPanelTitles[panelId]}</span>
            </button>
            {desktopPanels[panelId]}
          </div>
        ))}
      </section>

      <section className="mobile-pages" aria-label="Swipe pages">
        <article className="mobile-page">
          <div className="mobile-page-head">
            <span>Page 1</span>
            <strong>Device</strong>
          </div>
          <div className="mobile-stack">
            <MainPage state={state} actions={actions} />
          </div>
        </article>
        <article className="mobile-page">
          <div className="mobile-page-head">
            <span>Page 2</span>
            <strong>Gestures</strong>
          </div>
          <div className="mobile-stack">
            <GesturePanel state={state} onChange={actions.updateGesture} />
          </div>
        </article>
        <article className="mobile-page">
          <div className="mobile-page-head">
            <span>Page 3</span>
            <strong>Diagnostics</strong>
          </div>
          <div className="mobile-stack">
            <DiagnosticsPage state={state} channels={channels} actions={actions} />
          </div>
        </article>
      </section>

      {notification ? (
        <div className="toast">
          <div>
            <strong>{notification.title}</strong>
            <p>{notification.body}</p>
          </div>
        </div>
      ) : null}
    </main>
  );
}
