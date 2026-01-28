import React, { memo, forwardRef } from "react";
import { motion } from "framer-motion";
import { TableCell } from "../ui/table";
import { FileIcon, CheckCircle2, Zap } from "lucide-react";

/* ---------- Utils ---------- */
const formatSize = (bytes: number): string => {
  if (!bytes || bytes <= 0) return "0 Bytes";
  const k = 1024;
  const sizes = ["Bytes", "KB", "MB", "GB", "TB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`;
};

/* ---------- Props ---------- */
interface DownloadRowProps {
  data: any;
  isSelected: boolean;
  onSelect: () => void;
  onDoubleClick: (data: any) => void;
}

/* ---------- Component ---------- */
export const DownloadRow = memo(
  forwardRef<HTMLTableRowElement, DownloadRowProps>(
    ({ data, isSelected, onSelect, onDoubleClick }, ref) => {
      const total = Number(data.total_size ?? 0);
      const downloaded = Number(data.downloaded ?? 0);
      const speed = Number(data.speed ?? 0);

      const status = (data.status ?? "unknown").toLowerCase();
      const isCompleted = status === "completed";
      const isDownloading = status === "downloading";
      const isUnknownSize = total === 0 && isDownloading;

      const progress = isCompleted
        ? 100
        : total > 0
          ? Math.min(Math.round((downloaded / total) * 100), 100)
          : 0;

      const speedMB = speed > 0 ? (speed / (1024 * 1024)).toFixed(2) : "0.00";

      const rawDate = data.created_at || data.CreatedAt;
      let displayDate = "N/A";

      if (rawDate) {
        // SQLite format ကို ISO ဖြစ်အောင် space ကို T နဲ့ အစားထိုးတယ်
        const dateObj = new Date(String(rawDate).replace(" ", "T"));
        if (!isNaN(dateObj.getTime())) {
          displayDate = dateObj.toLocaleDateString("en-GB", {
            day: "2-digit",
            month: "short",
            hour: "2-digit",
            minute: "2-digit",
          });
        }
      }

      return (
        <motion.tr
          ref={ref}
          onClick={onSelect}
          onDoubleClick={() => onDoubleClick(data)}
          className={`group cursor-pointer border-b border-white/[0.03] transition-colors ${
            isSelected ? "bg-gradient-to-r from-cyan-500/10 to-cyan-500/5" : "hover:bg-white/[0.02]"
          }`}
          whileHover={{ scale: 1.004 }}
          whileTap={{ scale: 0.996 }}
        >
          {/* =====================================================
              1️⃣ FILE DETAILS
          ===================================================== */}
          <TableCell className="pl-10 py-5">
            <div className="flex items-center gap-4">
              <div
                className={`w-12 h-12 rounded-2xl flex items-center justify-center shadow-lg transition-colors ${
                  isCompleted
                    ? "bg-emerald-500/20 text-emerald-400"
                    : isSelected
                      ? "bg-cyan-500/30 text-cyan-400"
                      : "bg-white/[0.05] text-slate-400"
                }`}
              >
                {isCompleted ? (
                  <CheckCircle2 size={24} strokeWidth={2.5} />
                ) : (
                  <FileIcon size={24} strokeWidth={1.8} />
                )}
              </div>

              <div className="flex flex-col min-w-0 max-w-[340px]">
                <span
                  className={`text-sm font-semibold truncate ${
                    isCompleted ? "text-emerald-300" : "text-slate-100"
                  }`}
                >
                  {data.file_name || "Unknown File"}
                </span>
                <span className="text-[11px] text-slate-500 truncate mt-0.5">{data.url || ""}</span>
              </div>
            </div>
          </TableCell>

          {/* =====================================================
              2️⃣ SIZE
          ===================================================== */}
          <TableCell className="text-center text-sm font-medium text-slate-300">
            {isUnknownSize ? (
              <span className="text-cyan-400 font-semibold">Unknown</span>
            ) : (
              formatSize(total)
            )}
          </TableCell>

          {/* =====================================================
              3️⃣ STATUS
          ===================================================== */}
          <TableCell className="text-center">
            <span
              className={`inline-flex items-center px-3 py-1 rounded-full text-[11px] font-bold uppercase tracking-wider border ${
                isCompleted
                  ? "bg-emerald-500/20 text-emerald-300 border-emerald-500/30"
                  : isDownloading
                    ? "bg-cyan-500/20 text-cyan-300 border-cyan-500/30 animate-pulse"
                    : "bg-slate-700/50 text-slate-400 border-slate-600/50"
              }`}
            >
              {status}
            </span>
          </TableCell>

          {/* =====================================================
              4️⃣ PROGRESS
          ===================================================== */}
          <TableCell className="w-[220px]">
            <div className="px-3 space-y-2">
              {isCompleted ? (
                <div className="flex items-center justify-center gap-2 text-emerald-300 font-semibold text-sm">
                  <CheckCircle2 size={18} />
                  <span>COMPLETED</span>
                </div>
              ) : (
                <>
                  <div className="flex justify-between items-center text-[11px] font-mono">
                    <span className="text-cyan-300 font-bold">{progress}%</span>
                    <span className="text-slate-400">
                      {formatSize(downloaded)} / {isUnknownSize ? "Unknown" : formatSize(total)}
                    </span>
                  </div>

                  <div className="h-2 w-full bg-white/[0.06] rounded-full overflow-hidden">
                    {isUnknownSize ? (
                      <motion.div
                        className="h-full bg-gradient-to-r from-cyan-500 via-blue-500 to-cyan-500 bg-[length:300%_100%]"
                        animate={{ x: ["-100%", "100%"] }}
                        transition={{
                          duration: 3,
                          repeat: Infinity,
                          ease: "linear",
                        }}
                      />
                    ) : (
                      <motion.div
                        className="h-full bg-gradient-to-r from-cyan-500 to-blue-500"
                        animate={{ width: `${progress}%` }}
                        transition={{ duration: 0.4, ease: "easeOut" }}
                      />
                    )}
                  </div>
                </>
              )}
            </div>
          </TableCell>

          {/* =====================================================
              5️⃣ SPEED
          ===================================================== */}
          <TableCell className="text-right pr-12">
            {isCompleted ? (
              <span className="text-emerald-300 font-semibold">—</span>
            ) : (
              <div className="inline-flex items-center gap-1.5 text-[11px] text-cyan-300 font-bold">
                {/* 💡 Motion component နဲ့ အုပ်ပြီး Animation ထည့်မယ် */}
                <motion.div
                  animate={{
                    scale: [1, 1.2, 1],
                    opacity: [0.7, 1, 0.7],
                    filter: [
                      "drop-shadow(0 0 2px rgba(250,204,21,0.4))",
                      "drop-shadow(0 0 8px rgba(250,204,21,0.8))",
                      "drop-shadow(0 0 2px rgba(250,204,21,0.4))",
                    ],
                  }}
                  transition={{
                    duration: 0.8,
                    repeat: Infinity,
                    ease: "easeInOut",
                  }}
                >
                  <Zap size={12} className="text-yellow-400 fill-yellow-400" />
                </motion.div>

                <span>{speedMB} MB/s</span>
              </div>
            )}
          </TableCell>

          <TableCell className="text-center text-[10px] font-mono text-slate-500 uppercase">
            {displayDate}
          </TableCell>
        </motion.tr>
      );
    }
  )
);

DownloadRow.displayName = "DownloadRow";
