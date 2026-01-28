import React, { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "../ui/table";
import { DownloadRow } from "./DownloadRow";
import { useDownloadStore } from "../../store/downloadStore";
import PropertiesWindow from "./PropertiesWindow";
import { Inbox, ArrowDownToLine, Zap, DownloadCloud } from "lucide-react";

interface DownloadTableProps {
  tasks?: any[]; // optional အနေနဲ့ ထားပါ (Dashboard က ပို့ခဲ့ရင် သုံးဖို့)
}

export const DownloadTable = ({ tasks }: DownloadTableProps) => {
  const [selectedProp, setSelectedProp] = useState<any>(null);
  const { downloads, selectedId, selectDownload, activeTab } = useDownloadStore();

  const displayData = tasks || downloads;

  const filteredDownloads = displayData.filter((d: any) => {
    if (activeTab === "Unfinished") return d.status !== "completed";
    if (activeTab === "Completed") return d.status === "completed";
    return true;
  });

  return (
    <div className="flex-1 flex flex-col w-full h-full relative overflow-hidden bg-gradient-to-b from-[#0d0f14] to-[#0b0d11]">
      {/* No Tasks Overlay */}
      <AnimatePresence>
        {filteredDownloads.length === 0 && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="absolute inset-0 z-0 flex items-center justify-center pointer-events-none"
            style={{ height: "calc(100% - 64px)" }} // header အတွက် ချိန်ညှိ
          >
            <NoTasks />
          </motion.div>
        )}
      </AnimatePresence>

      {/* Main Content */}
      <div className="flex-1 overflow-auto custom-scrollbar h-full z-10 relative">
        {filteredDownloads.length > 0 && (
          <Table className="min-w-[1000px] border-collapse relative">
            <TableHeader className="bg-[#0b0d11]/95 backdrop-blur-xl sticky top-0 z-30 border-b border-white/[0.06] shadow-lg">
              <TableRow className="hover:bg-transparent border-none">
                <TableHead className="w-[40%] h-14 text-[10px] uppercase font-black tracking-[0.25em] pl-12 text-slate-400">
                  File Details
                </TableHead>
                <TableHead className="text-[10px] uppercase font-black tracking-[0.25em] text-center text-slate-400">
                  Size
                </TableHead>
                <TableHead className="text-[10px] uppercase font-black tracking-[0.25em] text-center text-slate-400">
                  Status
                </TableHead>
                <TableHead className="w-[220px] text-[10px] uppercase font-black tracking-[0.25em] text-slate-400">
                  Progress
                </TableHead>
                <TableHead className="text-right text-[10px] uppercase font-black tracking-[0.25em] pr-12 text-slate-400">
                  Speed
                </TableHead>
                <TableHead className="text-[10px] uppercase font-black tracking-[0.25em] text-center text-slate-400">
                  Date
                </TableHead>
              </TableRow>
            </TableHeader>

            <TableBody>
              <AnimatePresence mode="popLayout">
                {filteredDownloads.map((d) => (
                  <DownloadRow
                    key={d.id}
                    data={d}
                    isSelected={String(d.id) === String(selectedId)}
                    onSelect={() => selectDownload(d.id)}
                    onDoubleClick={() => setSelectedProp(d)}
                  />
                ))}
              </AnimatePresence>
            </TableBody>
          </Table>
        )}

        {/* Bottom padding */}
        <div className="h-12" />
      </div>

      {/* Properties Window */}
      <AnimatePresence>
        {selectedProp && (
          <PropertiesWindow download={selectedProp} onClose={() => setSelectedProp(null)} />
        )}
      </AnimatePresence>
    </div>
  );
};

/* ---------- Enhanced No Tasks Component ---------- */
const NoTasks = () => {
  return (
    <div className="flex flex-col items-center justify-center w-full h-full relative">
      {/* Background glow effect */}
      <div className="absolute inset-0 bg-gradient-radial from-cyan-500/5 via-transparent to-transparent pointer-events-none" />

      <motion.div
        initial={{ opacity: 0, scale: 0.92, y: 30 }}
        animate={{ opacity: 1, scale: 1, y: 0 }}
        exit={{ opacity: 0, scale: 0.92, y: -30 }}
        transition={{ duration: 0.6, ease: [0.22, 1, 0.36, 1] }}
        className="relative z-10 flex flex-col items-center gap-8"
      >
        {/* Animated icon container */}
        <motion.div
          animate={{ rotate: [0, 5, -5, 0] }}
          transition={{ duration: 6, repeat: Infinity, ease: "easeInOut" }}
          className="relative"
        >
          <div className="w-32 h-32 rounded-full bg-cyan-500/10 blur-3xl absolute inset-0 animate-pulse" />
          <div className="w-28 h-28 rounded-[2.5rem] bg-gradient-to-br from-white/[0.08] to-white/[0.02] border border-white/[0.12] flex items-center justify-center shadow-2xl backdrop-blur-2xl relative z-10">
            <Inbox size={48} className="text-slate-400/50" strokeWidth={1.2} />
            <motion.div
              animate={{ y: [0, -12, 0], scale: [1, 1.1, 1] }}
              transition={{ duration: 3, repeat: Infinity, ease: "easeInOut" }}
              className="absolute -top-4 -right-4 p-3 rounded-2xl bg-cyan-500 shadow-[0_0_30px_rgba(34,211,238,0.6)] text-black"
            >
              <ArrowDownToLine size={22} strokeWidth={3} />
            </motion.div>
          </div>
        </motion.div>

        {/* Text content */}
        <div className="text-center space-y-4 px-10 max-w-md">
          <h3 className="text-2xl font-black uppercase tracking-[0.35em] bg-gradient-to-b from-white to-white/30 bg-clip-text text-transparent">
            No Active Downloads
          </h3>
          <p className="text-sm text-slate-400 leading-relaxed">
            Your high-speed engine is ready and waiting <br />
            Add a new task to start downloading
          </p>
        </div>

        {/* Status indicator */}
        <motion.div
          animate={{ opacity: [0.4, 0.8, 0.4] }}
          transition={{ duration: 3, repeat: Infinity, ease: "easeInOut" }}
          className="flex items-center gap-3 px-6 py-2.5 rounded-full bg-white/[0.04] border border-white/[0.08] text-xs font-black text-cyan-400/90 uppercase tracking-[0.25em] shadow-inner"
        >
          <Zap size={14} fill="currentColor" />
          <span>Engine Online & Idle</span>
        </motion.div>
      </motion.div>
    </div>
  );
};
