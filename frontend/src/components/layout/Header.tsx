import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Search, Plus, Play, Square, Trash2 } from "lucide-react";
import { AddDownloadModal } from "../download/AddDownloadModal";
import { DeleteConfirmModal } from "../modals/DeleteConfirmModal";
import { useDownloadStore } from "../../store/downloadStore";

// ✅ Backend Methods
import { ResumeDownload, PauseDownload, DeleteDownload } from "../../../wailsjs/go/app/App";

export function Header() {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState(false);

  const selectedId = useDownloadStore((s) => s.selectedId);
  const selectedDownload = useDownloadStore((s) => s.getSelectedDownload());
  const fetchDownloads = useDownloadStore((s) => s.fetchDownloads);

  const handleResume = async () => {
    if (!selectedId) return;
    try {
      await ResumeDownload(selectedId);
      await fetchDownloads();
    } catch (e) {
      console.error(e);
    }
  };

  const handlePause = async () => {
    if (!selectedId) return;
    try {
      await PauseDownload(selectedId);
      await fetchDownloads();
    } catch (e) {
      console.error(e);
    }
  };

  const handleDeleteClick = () => {
    if (selectedId) {
      setIsDeleteModalOpen(true);
    }
  };

  const handleConfirmDelete = async () => {
    if (!selectedId) return;
    try {
      await DeleteDownload(selectedId);
      useDownloadStore.getState().selectDownload(null);
      await fetchDownloads();
      setIsDeleteModalOpen(false);
    } catch (e) {
      console.error(e);
    }
  };

  return (
    <>
      <motion.header
        initial={{ y: -50, opacity: 0 }}
        animate={{ y: 0, opacity: 1 }}
        className="sticky top-0 z-50 h-20 px-8 border-b border-white/[0.03] bg-[#0d0f14]/80 backdrop-blur-xl"
      >
        <div className="relative h-full flex items-center justify-between gap-10">
          {/* ၁။ Search Bar */}
          <div className="flex-1 max-w-md">
            <div className="relative group">
              <Search
                size={14}
                className="absolute left-4 top-1/2 -translate-y-1/2 text-slate-600 group-focus-within:text-cyan-500 transition-colors"
              />
              <input
                placeholder="Search tasks..."
                className="w-full bg-white/[0.03] border border-white/[0.05] rounded-xl py-2.5 pl-11 pr-4 text-xs text-white focus:outline-none focus:border-cyan-500/30 transition-all placeholder:text-slate-700"
              />
            </div>
          </div>

          {/* ၂။ Action Buttons & Add Task */}
          <div className="flex items-center gap-3">
            <AnimatePresence mode="wait">
              {selectedId ? (
                <motion.div
                  key="action-bar-active"
                  initial={{ x: 20, opacity: 0 }}
                  animate={{ x: 0, opacity: 1 }}
                  exit={{ x: 20, opacity: 0 }}
                  className="flex items-center gap-1 bg-cyan-500/5 p-1 rounded-xl border border-cyan-500/10"
                >
                  <div className="px-3 py-1 hidden xl:block border-r border-white/5 mr-1">
                    <p className="text-[10px] text-slate-500 max-w-[150px] truncate font-medium">
                      {selectedDownload?.file_name}
                    </p>
                  </div>

                  <ActionButton
                    icon={<Play size={16} />}
                    label="Resume"
                    onClick={handleResume}
                    color="text-cyan-500 hover:bg-cyan-500/20"
                  />
                  <ActionButton
                    icon={<Square size={14} />}
                    label="Pause"
                    onClick={handlePause}
                    disabled={selectedDownload?.status !== "downloading"}
                    color={
                      selectedDownload?.status === "downloading"
                        ? "text-yellow-500"
                        : "text-slate-700 opacity-50"
                    }
                  />
                  <ActionButton
                    icon={<Trash2 size={16} />}
                    label="Delete"
                    onClick={handleDeleteClick}
                    color="text-red-500 hover:bg-red-500/20"
                  />
                </motion.div>
              ) : null}
            </AnimatePresence>

            <motion.button
              whileHover={{ scale: 1.02 }}
              whileTap={{ scale: 0.98 }}
              onClick={() => setIsModalOpen(true)}
              className="flex items-center gap-2 px-5 py-2.5 rounded-xl bg-white text-black font-bold transition-all duration-300"
            >
              <Plus size={16} strokeWidth={3} />
              <span className="text-[11px] uppercase tracking-wider">Add Task</span>
            </motion.button>
          </div>
        </div>
      </motion.header>

      <div className="modal-container">
        <AddDownloadModal open={isModalOpen} onClose={() => setIsModalOpen(false)} />

        <DeleteConfirmModal
          isOpen={isDeleteModalOpen}
          onClose={() => setIsDeleteModalOpen(false)}
          onConfirm={handleConfirmDelete}
        />
      </div>
    </>
  );
}

function ActionButton({ icon, label, onClick, color }: any) {
  return (
    <motion.button
      whileHover={{ y: -2, backgroundColor: "rgba(255,255,255,0.05)" }}
      whileTap={{ scale: 0.9 }}
      onClick={onClick}
      title={label}
      className={`p-2.5 rounded-xl transition-all text-slate-500 ${color}`}
    >
      {icon}
    </motion.button>
  );
}
