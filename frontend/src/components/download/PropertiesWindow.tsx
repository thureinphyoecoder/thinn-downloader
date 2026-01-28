import { motion, AnimatePresence } from "framer-motion";
import {
  X,
  FileText,
  Globe,
  Info,
  FolderOpen,
  ShieldCheck,
  Calendar,
  HardDrive,
} from "lucide-react";
import { OpenFileLocation } from "../../../wailsjs/go/app/App";

// export default နဲ့ သေချာပေးလိုက်ပါ
export default function PropertiesWindow({
  download,
  onClose,
}: {
  download: any;
  onClose: () => void;
}) {
  if (!download) return null;

  // formatSize function (Frontend မှာ ရှာပြင်ပါ)
  const formatSize = (bytes: number) => {
    if (bytes === 0) return "0 Bytes";
    const k = 1024; // 1000 မဟုတ်ရဘူးနော်
    const sizes = ["Bytes", "KB", "MB", "GB", "TB"];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
  };

  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/80 backdrop-blur-md p-4">
      <motion.div
        initial={{ opacity: 0, scale: 0.9, y: 20 }}
        animate={{ opacity: 1, scale: 1, y: 0 }}
        exit={{ opacity: 0, scale: 0.9, y: 20 }}
        className="w-full max-w-[480px] bg-[#0f1115] rounded-[2.5rem] border border-white/10 shadow-[0_32px_64px_rgba(0,0,0,0.8)] overflow-hidden"
      >
        {/* Title Bar */}
        <div className="h-14 bg-white/[0.02] border-b border-white/[0.05] flex items-center justify-between px-6">
          <div className="flex items-center gap-3">
            <div className="p-1.5 rounded-lg bg-cyan-500/10 text-cyan-500">
              <Info size={14} />
            </div>
            <span className="text-[10px] font-black text-slate-400 uppercase tracking-[0.2em]">
              Object Properties
            </span>
          </div>
          <button
            onClick={onClose}
            className="p-2 hover:bg-white/5 rounded-xl text-slate-500 hover:text-white transition-all"
          >
            <X size={20} />
          </button>
        </div>

        <div className="p-8 space-y-8">
          {/* File Identity Card */}
          <div className="flex gap-6 items-center p-4 rounded-3xl bg-white/[0.02] border border-white/[0.05]">
            <div className="w-16 h-16 bg-gradient-to-br from-cyan-500/20 to-blue-600/10 rounded-2xl flex items-center justify-center text-cyan-400 shrink-0 shadow-inner">
              <FileText size={32} strokeWidth={1.5} />
            </div>
            <div className="min-w-0">
              <h4 className="text-base font-bold text-white truncate mb-1">{download.file_name}</h4>
              <div className="flex items-center gap-2 text-slate-500">
                <ShieldCheck size={12} className="text-green-500/50" />
                <p className="text-[10px] font-medium tracking-tight uppercase">
                  Verified Resource
                </p>
              </div>
            </div>
          </div>

          {/* Properties Grid */}
          <div className="grid grid-cols-1 gap-5">
            <PropertyItem
              icon={<Globe size={14} />}
              label="Source Link"
              value={download.url}
              isUrl
            />
            <PropertyItem
              icon={<FolderOpen size={14} />}
              label="Local Path"
              value={download.file_path || "Path not available"}
            />

            <div className="grid grid-cols-2 gap-4">
              <div className="p-4 rounded-2xl bg-white/[0.01] border border-white/[0.03] space-y-1">
                <p className="text-[9px] font-black text-slate-600 uppercase tracking-widest">
                  Status
                </p>
                <p className="text-xs font-bold text-cyan-400 capitalize">{download.status}</p>
              </div>
              <div className="p-4 rounded-2xl bg-white/[0.01] border border-white/[0.03] space-y-1">
                <p className="text-[9px] font-black text-slate-600 uppercase tracking-widest">
                  File Size
                </p>
                <p className="text-xs font-mono text-white font-bold">
                  {formatSize(download.total_size)}
                </p>
              </div>
            </div>
          </div>

          {/* Bottom Action Bar */}
          <div className="flex gap-4 pt-4">
            <button
              onClick={onClose}
              className="flex-1 h-12 bg-white/[0.03] hover:bg-white/[0.08] text-slate-300 text-[11px] font-black uppercase tracking-widest rounded-2xl transition-all border border-white/5"
            >
              Close
            </button>
            <button
              onClick={async () => {
                try {
                  // 💡 Backend က ပို့လိုက်တဲ့ file_path ကို သုံးမယ်
                  const fullPath = download.file_path;

                  if (!fullPath) {
                    alert("File path not found in record.");
                    return;
                  }

                  await OpenFileLocation(fullPath);
                } catch (err) {
                  console.error("OpenFileLocation failed:", err);
                }
              }}
              className="flex-1 h-12 bg-[#0091ff] hover:bg-[#007ceb] text-white text-[11px] font-black uppercase tracking-widest rounded-2xl shadow-lg shadow-blue-500/20 transition-all hover:scale-[1.02] active:scale-95"
            >
              Open Location
            </button>
          </div>
        </div>
      </motion.div>
    </div>
  );
}

function PropertyItem({ icon, label, value, isUrl }: any) {
  return (
    <div className="space-y-2">
      <div className="flex items-center gap-2 text-slate-500">
        {icon}
        <span className="text-[9px] font-black uppercase tracking-widest">{label}</span>
      </div>
      <div
        className={`text-[11px] p-3.5 rounded-2xl bg-white/[0.01] border border-white/[0.03] break-all font-medium ${
          isUrl ? "text-cyan-500/60" : "text-slate-400"
        }`}
      >
        {value}
      </div>
    </div>
  );
}
