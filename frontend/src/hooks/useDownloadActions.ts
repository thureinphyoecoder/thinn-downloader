import { useState } from "react";
import { StartNewDownload, PauseDownload, ResumeDownload } from "../../wailsjs/go/app/App";
import { useDownloadStore } from "@/store/downloadStore";

export function useDownloadActions() {
  const selectedId = useDownloadStore((s) => s.selectedId);
  const fetchDownloads = useDownloadStore((s) => s.fetchDownloads);

  const [open, setOpen] = useState(false);
  const [url, setUrl] = useState("");

  const startDownload = async () => {
    if (!url) return;
    try {
      // 💡 AddDownload ထက် StartNewDownload က ပိုပြီး current flow နဲ့ ကိုက်ပါတယ်
      const id = await StartNewDownload(url);
      setUrl("");
      setOpen(false);

      // 💡 Task အသစ်ကို Dashboard မှာ ချက်ချင်းမြင်ရအောင် fetch တစ်ချက်လုပ်ပေးမယ်
      await fetchDownloads();
    } catch (err) {
      console.error(err);
    }
  };

  const pauseSelected = async () => {
    if (!selectedId) return;
    await PauseDownload(selectedId);
    await fetchDownloads();
  };

  const resumeSelected = async () => {
    if (!selectedId) return;
    await ResumeDownload(selectedId);
    await fetchDownloads();
  };

  return {
    open,
    setOpen,
    url,
    setUrl,

    startDownload,
    pauseSelected,
    resumeSelected,
  };
}
