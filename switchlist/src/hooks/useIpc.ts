import { invoke } from "@tauri-apps/api/core";

export function useIpc() {
  const call = async <T>(command: string, args?: any): Promise<T> => {
    try {
      const result = await invoke<T>(command, args);
      return result;
    } catch (error) {
      console.error(`IPC command failed: ${command}`, error);
      throw error;
    }
  };

  return { call };
}
