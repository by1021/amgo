import type { CapacitorConfig } from "@capacitor/cli";
import shell from "../android/capacitor.config.json";

// Resolve the native project from the package that owns the Capacitor plugins.
const config: CapacitorConfig = {
  ...shell,
  android: { path: "../android" },
  webDir: "build/android",
};
export default config;
