export type FileDownloadEvent = {
  type: "file";
  id: string;
  status: "probing" | "downloading" | "paused" | "completed" | "failed";
  downloaded: number;
  total_size: number;
  speed: number;
  file_name?: string;
};

export type VideoDownloadEvent = {
  type: "video";
  id: string;
  status: "downloading" | "paused" | "completed" | "failed";
  percent: number;
  speed: number;
  eta?: number;
  file_name?: string;
};

export type DownloadEvent = FileDownloadEvent | VideoDownloadEvent;

// --------------------
// UI Derived State
// --------------------

export type DownloadUIState = {
  progress: number;
  speed: string;
  transferred: string;
  status: string;

  // ✅ extra fields UI uses
  downloadedMB?: string;
  totalMB?: string;
  probing?: boolean;
};

// ခင်ဗျားမှာ ရှိပြီးသား Event types တွေရဲ့ အောက်မှာ ဒါလေး ထည့်လိုက်ပါ

export interface DownloadItem {
  id: string;
  file_name: string;
  url: string;
  status: "probing" | "downloading" | "paused" | "completed" | "failed" | "queued";
  total_size: number;
  downloaded: number; // 💡 downloaded_size ကို ဒါနဲ့ အစားထိုးလိုက်ပါ
  speed: number;
  eta: number;
  error_message?: string;
  type?: "file" | "video";
  created_at: string;
}
