import React, { useRef, useState } from "react";
import { useI18n } from "../i18n";
import {
  loadWorkbenchDevices, loadWorkbenchSnapshot, revokeWorkbenchDevice,
  type WorkbenchDevice, type WorkbenchSnapshot,
} from "../services/workbench";
import "./WorkbenchPanel.css";

type Props = {
  onProject: (root: string, newSession: boolean) => Promise<void>;
};

// Hand off to the normal composer and viewer so a new conversation gets the
// same accepted key, replay cursor, cancel button and permission cards as any other.
export function WorkbenchPanel({ onProject }: Props) {
  const { t, formatDateTime } = useI18n();
  const dialog = useRef<HTMLDialogElement>(null);
  const [snapshot, setSnapshot] = useState<WorkbenchSnapshot>();
  const [devices, setDevices] = useState<WorkbenchDevice[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("common.loadingFailed"));
    } finally {
      setBusy(false);
    }
  }

  async function refresh() {
    const [next, paired] = await Promise.all([loadWorkbenchSnapshot(), loadWorkbenchDevices()]);
    setSnapshot(next);
    setDevices(paired);
  }

  function select(root: string, newSession: boolean) {
    void run(async () => {
      await onProject(root, newSession);
      dialog.current?.close();
    });
  }

  function revoke(id: string) {
    if (!window.confirm(t("workbench.confirm", { id }))) return;
    void run(async () => {
      await revokeWorkbenchDevice(id);
      setDevices(items => items.filter(item => item.client_id !== id));
      await refresh();
    });
  }

  return <>
    <button className="workbench-launch" type="button" aria-haspopup="dialog"
      onClick={() => {
        dialog.current?.showModal();
        if (!busy) void run(refresh);
      }}>{t("workbench.title")}</button>
    <dialog ref={dialog} className="workbench" aria-label={t("workbench.title")}>
      <header>
        <strong>{t("workbench.title")}</strong>
        <button type="button" disabled={busy} onClick={() => void run(refresh)}>{t("common.refresh")}</button>
        <button type="button" onClick={() => dialog.current?.close()}>{t("common.close")}</button>
      </header>
      {error && <p role="alert">{error}</p>}
      {busy && <p role="status">{t("common.loading")}</p>}
      {snapshot && <>
        <section>
          <h3>Host · {snapshot.connection?.node_id || "—"}</h3>
          {t(snapshot.host?.alive ? "workbench.online" : "workbench.offline")} · {t("workbench.sessions", { count: snapshot.host?.sessions || 0 })}
        </section>
        <section>
          <h3>Agents</h3>
          {snapshot.agents?.map(agent => <div key={agent.name}>
            <span>{agent.name}</span>
            <span>{agent.launchable ? agent.version || t("workbench.ready") : agent.error || t("workbench.unavailable")}</span>
          </div>)}
        </section>
        <section>
          <h3>{t("workbench.projects")}</h3>
          <p>{t("workbench.hint")}</p>
          {snapshot.projects?.map(project => <div key={project.id}>
            <button type="button" disabled={busy} onClick={() => select(project.id, false)}>{project.display_name || project.id}</button>
            <button type="button" disabled={busy} onClick={() => select(project.id, true)}>{t("blueRing.action.newSession")}</button>
          </div>)}
        </section>
        <section>
          <h3>{t("workbench.devices")}</h3>
          {devices.map(device => <div key={device.client_id}>
            <span>{device.client_id}<small>{formatDateTime(device.last_seen_at)}</small></span>
            {device.client_id === snapshot.connection?.client_id
              ? <strong>{t("workbench.current")}</strong>
              : <button type="button" disabled={busy} onClick={() => revoke(device.client_id)}>{t("workbench.revoke")}</button>}
          </div>)}
        </section>
      </>}
    </dialog>
  </>;
}
