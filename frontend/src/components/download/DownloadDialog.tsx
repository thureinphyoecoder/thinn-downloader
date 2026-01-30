import { useEffect, useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Pause, Play, X, Zap, FolderOpen, Globe, HardDrive } from "lucide-react";
import { EventsOn, EventsOff } from "../../../wailsjs/runtime/runtime";
import {
  StartNewDownload,
  PauseDownload,
  ResumeDownload,
  OpenFileLocation,
} from "../../../wailsjs/go/app/App";
import { useDownloadStore } from "../../store/downloadStore";

export default function DownloadDialog({ url, dialogId, onClose }: any) {
  const [progress, setProgress] = useState<any>({
    id: dialogId || null,
    downloaded: 0,
    total_size: 0,
    speed: 0,
    status: "ready",
    file_name: "Detecting stream...",
    file_path: "",
  });

  const [activeId, setActiveId] = useState<string | null>(dialogId);

  // 💡 Event listener setup
  useEffect(() => {
    const handler = (data: any) => {
      // 💡 အရေးကြီးဆုံးအချက်: Go က ပို့တဲ့ ID နဲ့ Dialog ရဲ့ ID ကို သေချာတိုက်စစ်ပါ
      if (data.id === activeId || data.id === dialogId) {
        setProgress((prev: any) => {
          // Go ဘက်က 'downloaded' ကို 0-100 range နဲ့ ပို့နေတာလား
          // ဒါမှမဟုတ် bytes အစစ်နဲ့ ပို့နေတာလားဆိုတာပေါ်မူတည်ပြီး တွက်ရမယ်

          return {
            ...prev,
            status: data.status || prev.status,
            // Go ဘက်က 'downloaded' ဆိုတဲ့ key နဲ့ ပို့တာ သေချာပါစေ
            downloaded: data.downloaded ?? prev.downloaded,
            total_size: data.total_size ?? prev.total_size,
            speed: data.speed ?? prev.speed,
            file_name: data.file_name ?? prev.file_name,
          };
        });
      }
      useDownloadStore.getState().updateDownload(data);
    };

    EventsOn("download:update", handler);
    return () => EventsOff("download:update");
  }, [activeId, dialogId]);

  const formatSize = (bytes: number) => {
    if (!bytes || bytes === 0) return "0 B";
    const k = 1024;
    const sizes = ["B", "KB", "MB", "GB", "TB"];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
  };

  const handleStart = async () => {
    setProgress((p: any) => ({ ...p, status: "starting" }));

    try {
      const id = await StartNewDownload(url);
      if (id) {
        setActiveId(id);
        setProgress((prev: any) => ({ ...prev, id: id }));
        await useDownloadStore.getState().fetchDownloads();
      } else {
        console.error("❌ No ID returned from StartNewDownload");
      }
    } catch (err) {
      console.error("❌ Failed to start download:", err);
      setProgress((p: any) => ({
        ...p,
        status: "failed",
        error: String(err),
      }));
    }
  };

  const handlePauseResume = async () => {
    if (!activeId) {
      console.warn("⚠️  No active ID for pause/resume");
      return;
    }

    try {
      if (progress.status === "paused") {
        console.log("▶️  Resuming download:", activeId);
        await ResumeDownload(activeId);
      } else {
        console.log("⏸️  Pausing download:", activeId);
        await PauseDownload(activeId);
      }
    } catch (err) {
      console.error("❌ Pause/Resume failed:", err);
    }
  };

  const percentage =
    progress.total_size > 0
      ? Math.min(Math.round((progress.downloaded / progress.total_size) * 100), 100)
      : progress.status === "downloading"
        ? progress.downloaded
        : 0;

  const speedMB = (progress.speed / 1024 / 1024).toFixed(2);

  return (
    <div className="h-full w-full bg-[#0d0f14] text-slate-200 overflow-hidden font-sans relative">
      <div className="absolute top-[-20%] left-[-10%] w-[60%] h-[60%] bg-cyan-500/10 blur-[120px] rounded-full" />

      <div className="relative z-10 h-full flex flex-col p-8">
        <div className="flex items-start justify-between mb-8">
          <div className="space-y-1 max-w-[85%]">
            <h2 className="text-xl font-black text-white truncate italic uppercase tracking-tight">
              {progress.file_name}
            </h2>
            <div className="flex items-center gap-2 text-slate-500">
              <Globe size={12} className="text-cyan-500" />
              <p className="text-[10px] font-mono truncate max-w-xs">{url}</p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-2 hover:bg-white/5 rounded-full text-slate-500 hover:text-white transition-all"
          >
            <X size={20} />
          </button>
        </div>

        <div className="flex-1 flex flex-col justify-center">
          <div className="flex justify-between items-baseline mb-3">
            <div className="flex items-center gap-3">
              <motion.div
                animate={
                  progress.status === "downloading"
                    ? { scale: [1, 1.2, 1], opacity: [0.5, 1, 0.5] }
                    : {}
                }
                transition={{ repeat: Infinity, duration: 1 }}
              >
                <Zap
                  size={22}
                  className={`${progress.status === "downloading" ? "text-yellow-400 fill-yellow-400" : "text-slate-600"}`}
                />
              </motion.div>
              <span className="text-5xl font-black italic tabular-nums text-white">
                {percentage}
                <span className="text-sm text-cyan-500 ml-1">%</span>
              </span>
            </div>
            <div className="text-right">
              <p className="text-xl font-black text-cyan-400 font-mono tracking-tighter">
                {speedMB} <span className="text-[10px] text-slate-500 uppercase">MB/s</span>
              </p>
            </div>
          </div>

          <div className="h-3 w-full bg-white/5 rounded-sm overflow-hidden p-[2px] border border-white/5">
            <motion.div
              className="h-full bg-gradient-to-r from-cyan-600 via-blue-500 to-cyan-400 shadow-[0_0_15px_rgba(6,182,212,0.4)]"
              animate={{ width: `${percentage}%` }}
              transition={{ duration: 0.5 }}
            />
          </div>

          <div className="flex justify-between mt-4 text-[10px] font-black uppercase tracking-widest text-slate-500">
            <div className="flex items-center gap-2">
              <HardDrive size={12} className="text-slate-600" />
              <span>
                {formatSize(progress.downloaded)} / {formatSize(progress.total_size)}
              </span>
            </div>
            <span className="text-cyan-600 italic">{progress.status}</span>
          </div>
        </div>

        <div className="mt-10">
          <AnimatePresence mode="wait">
            {progress.status === "ready" || progress.status === "starting" ? (
              <motion.button
                key="start"
                whileHover={{ scale: 1.01 }}
                whileTap={{ scale: 0.99 }}
                onClick={handleStart}
                disabled={progress.status === "starting"}
                className="w-full py-5 bg-white text-black font-black italic uppercase tracking-[0.2em] rounded-sm disabled:opacity-50"
              >
                {progress.status === "starting" ? "Initializing..." : "Start Download"}
              </motion.button>
            ) : progress.status === "completed" ? (
              <motion.button
                key="done"
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                onClick={() => OpenFileLocation(progress.file_path)}
                className="w-full py-5 bg-emerald-500 text-black font-black italic uppercase tracking-[0.2em] rounded-sm flex items-center justify-center gap-3"
              >
                <FolderOpen size={18} /> Open Directory
              </motion.button>
            ) : progress.status === "failed" ? (
              <motion.div
                key="error"
                className="w-full py-5 bg-red-500/20 border border-red-500/50 text-red-400 font-mono text-xs rounded-sm text-center"
              >
                Error: {progress.error || "Download failed"}
              </motion.div>
            ) : (
              <div className="grid grid-cols-2 gap-4">
                <button
                  onClick={handlePauseResume}
                  className="py-4 bg-white/5 hover:bg-white/10 border border-white/10 rounded-sm text-[11px] font-black uppercase tracking-widest transition-all flex items-center justify-center gap-2"
                >
                  {progress.status === "paused" ? (
                    <>
                      <Play size={14} className="fill-current" /> Resume
                    </>
                  ) : (
                    <>
                      <Pause size={14} className="fill-current" /> Pause
                    </>
                  )}
                </button>
                <button
                  onClick={onClose}
                  className="py-4 bg-red-500/10 hover:bg-red-500/20 border border-red-500/20 text-red-500 rounded-sm text-[11px] font-black uppercase tracking-widest transition-all"
                >
                  Abort
                </button>
              </div>
            )}
          </AnimatePresence>
        </div>
      </div>
    </div>
  );
}
