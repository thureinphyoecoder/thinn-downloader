import { useEffect } from "react";
import { useDownloadStore } from "../store/downloadStore";
import { EventsOn } from "../../wailsjs/runtime/runtime";

export const useDownloads = () => {
  const { fetchDownloads, updateDownload, downloads } = useDownloadStore();

  useEffect(() => {
    fetchDownloads(); // စဖွင့်ချင်း data ဆွဲမယ်

    // 💡 Backend က 'download:update' လွှတ်တိုင်း Store ကို update လုပ်ဖို့ ဒါက အသက်ပဲ!
    const off = EventsOn("download:update", (data: any) => {
      console.log("Realtime Update:", data); // Debug လုပ်ဖို့ ထည့်ထားပါ
      updateDownload(data);
    });

    return () => off();
  }, []);

  return { downloads };
};
