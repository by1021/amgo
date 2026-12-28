const LEGACY_STORAGE_KEYS: Record<string, string> = {
  amgo_token: "mindfs_token",
  amgo_api_base_url: "mindfs_api_base_url",
  amgo_ws_base_url: "mindfs_ws_base_url",
  amgo_launcher_nodes: "mindfs_launcher_nodes",
  "amgo-multi-project-session-list": "mindfs-multi-project-session-list",
  "amgo.relay.last_node_id": "mindfs.relay.last_node_id",
  "amgo-tree-sort-mode": "mindfs-tree-sort-mode",
  "amgo-directory-sort-overrides": "mindfs-directory-sort-overrides",
  "amgo-file-scroll-positions": "mindfs-file-scroll-positions",
  "amgo-last-root-id": "mindfs-last-root-id",
  "amgo-git-status-expanded": "mindfs-git-status-expanded",
  "amgo-git-history-expanded": "mindfs-git-history-expanded",
  "amgo-task-template-selection": "mindfs-task-template-selection",
  "amgo-mobile-enter-key-sends": "mindfs-mobile-enter-key-sends",
  "amgo-sidebars-swapped": "mindfs-sidebars-swapped",
  "amgo-git-diff-side-by-side": "mindfs-git-diff-side-by-side",
  "amgo-task-create-worktree-pref": "mindfs-task-create-worktree-pref",
  "amgo-main-content-view": "mindfs-main-content-view",
  "amgo-default-main-content-view": "mindfs-default-main-content-view",
};

function canUseStorage(): boolean {
  return typeof window !== "undefined";
}

export function getStoredString(key: string): string | null {
  if (!canUseStorage()) {
    return null;
  }
  try {
    const current = window.localStorage.getItem(key);
    if (current !== null) {
      return current;
    }
  } catch {
    return null;
  }
  const legacyKey = LEGACY_STORAGE_KEYS[key];
  if (!legacyKey) {
    return null;
  }
  try {
    const legacy = window.localStorage.getItem(legacyKey);
    if (legacy === null) {
      return null;
    }
    try {
      window.localStorage.setItem(key, legacy);
      window.localStorage.removeItem(legacyKey);
    } catch {
      // Keep the old value available if storage is temporarily read-only.
    }
    return legacy;
  } catch {
    return null;
  }
}

export function setStoredString(key: string, value: string): void {
  if (!canUseStorage()) {
    return;
  }
  try {
    window.localStorage.setItem(key, value);
    const legacyKey = LEGACY_STORAGE_KEYS[key];
    if (legacyKey) {
      window.localStorage.removeItem(legacyKey);
    }
  } catch {}
}

export function removeStoredString(key: string): void {
  if (!canUseStorage()) {
    return;
  }
  try {
    window.localStorage.removeItem(key);
    const legacyKey = LEGACY_STORAGE_KEYS[key];
    if (legacyKey) {
      window.localStorage.removeItem(legacyKey);
    }
  } catch {}
}

const TOKEN_KEY = "amgo_token";
const API_BASE_URL_KEY = "amgo_api_base_url";
const WS_BASE_URL_KEY = "amgo_ws_base_url";
const LAUNCHER_NODES_KEY = "amgo_launcher_nodes";

export type LauncherNode = {
  id: string;
  name: string;
  url: string;
  createdAt: string;
  lastOpenedAt?: string;
};

export function getStoredToken(): string | null {
  return getStoredString(TOKEN_KEY);
}

export function setStoredToken(token: string): void {
  setStoredString(TOKEN_KEY, token);
}

export function clearStoredToken(): void {
  removeStoredString(TOKEN_KEY);
}

export function getStoredApiBaseURL(): string | null {
  return getStoredString(API_BASE_URL_KEY);
}

export function setStoredApiBaseURL(value: string): void {
  setStoredString(API_BASE_URL_KEY, value);
}

export function getStoredWsBaseURL(): string | null {
  return getStoredString(WS_BASE_URL_KEY);
}

export function setStoredWsBaseURL(value: string): void {
  setStoredString(WS_BASE_URL_KEY, value);
}

export function getStoredLauncherNodes(): LauncherNode[] {
  const raw = getStoredString(LAUNCHER_NODES_KEY);
  if (!raw) {
    return [];
  }
  try {
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) {
      return [];
    }
    return parsed
      .map((item): LauncherNode | null => {
        if (!item || typeof item !== "object") {
          return null;
        }
        const id = typeof item.id === "string" ? item.id.trim() : "";
        const name = typeof item.name === "string" ? item.name.trim() : "";
        const url = typeof item.url === "string" ? item.url.trim() : "";
        const createdAt = typeof item.createdAt === "string" ? item.createdAt.trim() : "";
        const lastOpenedAt =
          typeof item.lastOpenedAt === "string" ? item.lastOpenedAt.trim() : undefined;
        if (!id || !name || !url || !createdAt) {
          return null;
        }
        return { id, name, url, createdAt, lastOpenedAt };
      })
      .filter((item): item is LauncherNode => item !== null);
  } catch {
    return [];
  }
}

export function setStoredLauncherNodes(nodes: LauncherNode[]): void {
  setStoredString(LAUNCHER_NODES_KEY, JSON.stringify(nodes));
}
