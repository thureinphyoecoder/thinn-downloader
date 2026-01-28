import { create } from "zustand";
import { DownloadItem } from "../types/download";
import { GetDownloads } from "../../wailsjs/go/app/App";
import { notifyUser } from "../services/notificationService";
import { EventsOn } from "../../wailsjs/runtime/runtime";

type DownloadTab = "All" | "Unfinished" | "Completed";

interface DownloadState {
  downloads: DownloadItem[];
  selectedId: string | null;
  selectDownload: (id: string | null) => void;
  activeTab: DownloadTab;
  setActiveTab: (tab: DownloadTab) => void;
  fetchDownloads: () => Promise<void>;
  updateDownload: (data: any) => void;
  getSelectedDownload: () => DownloadItem | undefined;
  removeDownload: (id: string) => void;
}

export const useDownloadStore = create<DownloadState>((set, get) => ({
  downloads: [],
  selectedId: null,
  activeTab: "All",
  setActiveTab: (tab) => set({ activeTab: tab }),

  selectDownload: (id) => set({ selectedId: id === null ? null : String(id) }),

  fetchDownloads: async () => {
    try {
      const records = await GetDownloads();
      const items: DownloadItem[] = (records || []).map((r: any) => ({
        id: String(r.id || r.ID),
        file_name: r.file_name || r.FileName || "Unknown File",
        url: r.url || r.URL || "",
        status: (r.status || r.Status || "queued").toLowerCase(),
        total_size: Number(r.total_size || r.TotalSize || 0),
        downloaded: Number(r.downloaded || r.Downloaded || 0),
        speed: Number(r.speed || 0),
        eta: Number(r.eta || -1),
        created_at: r.created_at || r.CreatedAt || "",
      }));
      set({ downloads: items });
    } catch (err) {
      console.error("Fetch Downloads Error:", err);
      set({ downloads: [] });
    }
  },

  updateDownload: (data: any) =>
    set((state) => {
      const rawId = data.id || data.ID;
      if (!rawId) return state;

      const dataId = String(rawId);
      const index = state.downloads.findIndex((d) => String(d.id) === dataId);
      const existing = state.downloads[index];

      // 💡 Data Type တွေကို Number ဖြစ်အောင် သေချာပြောင်းပါ
      const incomingDownloaded =
        typeof data.downloaded !== "undefined"
          ? Number(data.downloaded)
          : existing?.downloaded || 0;
      const incomingTotal =
        data.total_size && data.total_size > 0
          ? Number(data.total_size)
          : existing?.total_size || 0;

      let newStatus = (
        data.status ||
        data.Status ||
        existing?.status ||
        "downloading"
      ).toLowerCase();

      // Logic: ဒေါင်းလုဒ်ပြီးသွားရင် status ကို completed ပြောင်းမယ်
      if (incomingTotal > 0 && incomingDownloaded >= incomingTotal) {
        newStatus = "completed";
      }

      const mappedData: Partial<DownloadItem> = {
        id: dataId,
        url: data.url || existing?.url,
        status: newStatus,
        file_name: data.file_name || existing?.file_name,
        total_size: incomingTotal,
        downloaded: incomingDownloaded,
        speed: newStatus === "completed" ? 0 : Number(data.speed ?? existing?.speed ?? 0),
        eta: newStatus === "completed" ? 0 : Number(data.eta ?? existing?.eta ?? -1),
        created_at: data.created_at || data.CreatedAt || existing?.created_at || "",
      };

      // Notification logic
      if (existing && existing.status !== "completed" && mappedData.status === "completed") {
        notifyUser("Download Complete! 🎉", `${mappedData.file_name} ကို ဒေါင်းလုဒ်ဆွဲပြီးပါပြီ။`);
      }

      if (index === -1) {
        // အသစ်ရောက်လာတဲ့ task ဆိုရင် list ရဲ့ ထိပ်ဆုံးကို ပို့မယ်
        return { downloads: [mappedData as DownloadItem, ...state.downloads] };
      }

      // ရှိပြီးသား task ဆိုရင် update လုပ်မယ်
      const newDownloads = [...state.downloads];
      newDownloads[index] = { ...newDownloads[index], ...mappedData };

      return { downloads: newDownloads };
    }),

  getSelectedDownload: () => {
    const { downloads, selectedId } = get();
    return downloads.find((d) => String(d.id) === String(selectedId));
  },

  removeDownload: (id: string) =>
    set((state) => ({
      downloads: state.downloads.filter((d) => String(d.id) !== String(id)),
      selectedId: state.selectedId === id ? null : state.selectedId,
    })),
}));

EventsOn("download:update", (data: any) => {
  // Backend က data လာတာနဲ့ store ထဲက updateDownload ကို လှမ်းခေါ်မယ်
  useDownloadStore.getState().updateDownload(data);
});
