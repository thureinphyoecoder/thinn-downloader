import { motion } from "framer-motion"; // Animation အတွက်
import { Folder, Clock, CheckCircle2, Download } from "lucide-react";

import { useDownloadStore } from "@/store/downloadStore";

export function Sidebar() {
  const downloads = useDownloadStore((state) => state.downloads);

  const activeTab = useDownloadStore((s) => s.activeTab);
  const setActiveTab = useDownloadStore((s) => s.setActiveTab);

  const allCount = downloads.length;
  const unfinishedCount = downloads.filter(
    (d) => d.status === "downloading" || d.status === "paused"
  ).length;
  const completedCount = downloads.filter((d) => d.status === "completed").length;

  return (
    <aside className="w-64 bg-[#080a0d] flex flex-col shrink-0 border-r border-white/[0.03] h-screen">
      {/* Logo Section */}
      <div className="h-20 flex items-center px-8 shrink-0">
        <div className="flex items-center gap-3">
          <motion.div
            whileHover={{ scale: 1.05 }}
            whileTap={{ scale: 0.95 }}
            className="h-9 w-9 rounded-xl bg-gradient-to-br from-cyan-400 to-purple-600 flex items-center justify-center shadow-lg shadow-cyan-500/10 cursor-pointer"
          >
            <Download size={20} className="text-white" strokeWidth={3} />
          </motion.div>
          <div className="flex flex-col">
            <span className="text-white font-black tracking-tighter text-lg leading-none">
              THINN
            </span>
            <span className="text-cyan-400 text-[10px] font-bold tracking-[0.2em]">DOWNLOADER</span>
          </div>
        </div>
      </div>

      {/* Menu Area */}
      <div className="flex-1 px-4 py-6 space-y-8 overflow-y-auto custom-scrollbar">
        <Section title="Collections">
          <Item
            icon={<Folder size={18} />}
            label="All Downloads"
            active={activeTab === "All"}
            onClick={() => setActiveTab("All")}
            count={allCount.toString()}
          />
          <Item
            icon={<Clock size={18} />}
            label="Unfinished"
            active={activeTab === "Unfinished"}
            onClick={() => setActiveTab("Unfinished")}
            count={unfinishedCount.toString()}
          />
          <Item
            icon={<CheckCircle2 size={18} />}
            label="Completed"
            active={activeTab === "Completed"}
            onClick={() => setActiveTab("Completed")}
            count={completedCount.toString()}
          />
        </Section>
      </div>
    </aside>
  );
}

/* ---------- helpers ---------- */

function Section({ title, children }: any) {
  return (
    <div className="space-y-3">
      <div className="px-4 text-[10px] font-black text-slate-600 tracking-[0.3em] uppercase">
        {title}
      </div>
      <div className="space-y-1">{children}</div>
    </div>
  );
}

function Item({ icon, label, active = false, count, onClick }: any) {
  return (
    <motion.div
      onClick={onClick}
      whileTap={{ scale: 0.98 }}
      className={`group relative flex items-center justify-between px-4 py-3 rounded-xl cursor-pointer transition-colors duration-300 ${
        active ? "text-cyan-400" : "text-slate-500 hover:text-slate-300"
      }`}
    >
      {/* Background Highlight Animation */}
      {active && (
        <motion.div
          layoutId="sidebar-active"
          className="absolute inset-0 bg-white/[0.05] border border-white/[0.03] rounded-xl z-0"
          transition={{ type: "spring", bounce: 0.2, duration: 0.6 }}
        />
      )}

      <div className="flex items-center gap-4 relative z-10">
        <span className={active ? "text-cyan-400" : "group-hover:text-cyan-400 transition-colors"}>
          {icon}
        </span>
        <span className="text-xs font-bold tracking-tight">{label}</span>
      </div>
    </motion.div>
  );
}
