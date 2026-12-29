import { appPath } from "./base";
import { protectedJSON } from "./api";

export type WorkbenchSnapshot = {
  host?: { alive?: boolean; sessions?: number; active_sessions?: number; processes?: number };
  projects?: Array<{ id: string; display_name?: string; root_path?: string; is_git_repo?: boolean }>;
  agents?: Array<{ name: string; installed?: boolean; launchable?: boolean; version?: string; error?: string; capabilities?: string[] }>;
  connection?: { client_id?: string; node_id?: string; e2ee_required?: boolean };
};

export type WorkbenchDevice = {
  client_id: string;
  created_at: string;
  last_seen_at: string;
  active: boolean;
};

export function loadWorkbenchSnapshot(): Promise<WorkbenchSnapshot> {
  return protectedJSON<WorkbenchSnapshot>(appPath("/api/workbench/snapshot"));
}

export function loadWorkbenchDevices(): Promise<WorkbenchDevice[]> {
  return protectedJSON<WorkbenchDevice[]>(appPath("/api/devices"));
}

export function revokeWorkbenchDevice(clientID: string): Promise<{ revoked: boolean; client_id: string }> {
  return protectedJSON<{ revoked: boolean; client_id: string }>(
    appPath(`/api/devices/${encodeURIComponent(clientID)}`),
    { method: "DELETE" },
  );
}
