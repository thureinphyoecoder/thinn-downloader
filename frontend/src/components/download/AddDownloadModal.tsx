import React, { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from "../ui/dialog";
import { Input } from "../ui/input";
import { Button } from "../ui/button";
import { Globe, Zap, Loader2, PlusCircle, AlertCircle } from "lucide-react";

// ✅ Backend Import
import { StartNewDownload } from "../../../wailsjs/go/app/App";
import { useDownloadStore } from "../../store/downloadStore";

interface AddDownloadModalProps {
  open: boolean;
  onClose: () => void;
}

export const AddDownloadModal = ({ open, onClose }: AddDownloadModalProps) => {
  const [url, setUrl] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fetchDownloads = useDownloadStore((state) => state.fetchDownloads);

  // 💡 URL ဟုတ်မဟုတ် စစ်ဆေးတဲ့ Function
  const isValidUrl = (string: string) => {
    try {
      const parsedUrl = new URL(string);
      return parsedUrl.protocol === "http:" || parsedUrl.protocol === "https:";
    } catch (_) {
      return false;
    }
  };

  const handleStartDownload = async () => {
    setError(null);

    // ၁။ ဘာမှမရိုက်ထားရင် စစ်မယ်
    if (!url.trim()) {
      setError("Please enter a valid resource link.");
      return;
    }

    // ၂။ URL ပုံစံ မှန်/မမှန် စစ်မယ်
    if (!isValidUrl(url.trim())) {
      setError("Invalid URL format. Make sure it starts with http:// or https://");
      return;
    }

    setLoading(true);
    try {
      // ၃။ Backend ကို ပို့မယ်
      await StartNewDownload(url.trim());

      // ၄။ အောင်မြင်ရင် Store ကို Update လုပ်ပြီး ပိတ်မယ်
      await fetchDownloads();
      setUrl("");
      onClose();
    } catch (err) {
      // ၅။ Backend Error (ဥပမာ- Network မရှိတာ၊ Link သေနေတာ) ကို ဖမ်းမယ်
      console.error("Backend Error:", err);
      setError("Failed to initialize engine. Please verify the link.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <AnimatePresence>
        {open && (
          <DialogContent
            forceMount
            className="bg-[#0b0d11] border-white/[0.05] text-slate-200 rounded-[2.5rem] sm:max-w-[500px] shadow-2xl overflow-hidden p-0 outline-none"
          >
            <motion.div
              initial={{ opacity: 0, scale: 0.95, y: 20 }}
              animate={{ opacity: 1, scale: 1, y: 0 }}
              exit={{ opacity: 0, scale: 0.95, y: 10 }}
              transition={{ type: "spring", duration: 0.4, bounce: 0.3 }}
            >
              {/* Header section */}
              <div className="bg-gradient-to-b from-white/[0.03] to-transparent px-10 pt-10 pb-6 border-b border-white/[0.03] relative">
                <div className="absolute top-0 right-0 w-32 h-32 bg-cyan-500/10 blur-[60px] rounded-full" />
                <DialogHeader>
                  <div className="flex items-center gap-3 mb-2">
                    <div className="p-2.5 rounded-2xl bg-cyan-500/10 border border-cyan-500/20">
                      <PlusCircle size={18} className="text-cyan-400" />
                    </div>
                    <DialogTitle className="text-cyan-400 uppercase tracking-[0.3em] text-[10px] font-black">
                      New Download Thread
                    </DialogTitle>
                  </div>
                  <p className="text-[12px] text-slate-500 font-medium ml-1">
                    Paste the link below to initialize THINN engine.
                  </p>
                </DialogHeader>
              </div>

              <div className="px-10 py-10 space-y-6">
                <div className="space-y-4">
                  <div className="flex items-center justify-between ml-1">
                    <label className="text-[10px] uppercase font-bold text-slate-500 tracking-widest">
                      Resource URL
                    </label>
                    <Globe size={14} className={error ? "text-red-500" : "text-slate-700"} />
                  </div>

                  <div className="relative group">
                    <Input
                      value={url}
                      onChange={(e) => {
                        setUrl(e.target.value);
                        if (error) setError(null);
                      }}
                      placeholder="https://example.com/file.zip"
                      className={`bg-black/60 border-white/[0.08] h-16 text-sm rounded-2xl transition-all pl-6 placeholder:text-slate-800 ${
                        error
                          ? "border-red-500/40 ring-1 ring-red-500/10"
                          : "focus:ring-cyan-500/50"
                      }`}
                      disabled={loading}
                    />

                    {/* Error Message Animation */}
                    <AnimatePresence>
                      {error && (
                        <motion.div
                          initial={{ opacity: 0, height: 0 }}
                          animate={{ opacity: 1, height: "auto" }}
                          exit={{ opacity: 0, height: 0 }}
                          className="flex items-center gap-2 mt-3 ml-1 text-red-400"
                        >
                          <AlertCircle size={12} />
                          <span className="text-[10px] font-bold uppercase tracking-wider">
                            {error}
                          </span>
                        </motion.div>
                      )}
                    </AnimatePresence>
                  </div>
                </div>

                <div className="p-5 rounded-2xl bg-cyan-500/[0.03] border border-cyan-500/10 flex gap-4 items-center">
                  <motion.div
                    animate={loading ? { rotate: 360 } : {}}
                    transition={{ repeat: Infinity, duration: 2, ease: "linear" }}
                  >
                    <Zap size={18} className={loading ? "text-cyan-400" : "text-cyan-500/40"} />
                  </motion.div>
                  <p className="text-[11px] text-slate-400 leading-relaxed font-medium">
                    Engine will automatically optimize{" "}
                    <span className="text-cyan-400">buffer sizes</span> based on your network.
                  </p>
                </div>
              </div>

              <DialogFooter className="px-10 pb-10 sm:justify-center">
                <Button
                  onClick={handleStartDownload}
                  disabled={loading || !url.trim()}
                  className={`w-full relative h-16 rounded-2xl font-black text-[11px] tracking-[0.2em] transition-all duration-300 active:scale-[0.98] ${
                    error
                      ? "bg-red-500/10 text-red-500 border border-red-500/20 hover:bg-red-500/20"
                      : "bg-white text-black hover:bg-cyan-400"
                  }`}
                >
                  <span className="relative z-10 flex items-center gap-3">
                    {loading ? (
                      <>
                        <Loader2 className="w-4 h-4 animate-spin" />
                        PREPARING ENGINE...
                      </>
                    ) : (
                      "START INTERCEPTION"
                    )}
                  </span>
                </Button>
              </DialogFooter>
            </motion.div>
          </DialogContent>
        )}
      </AnimatePresence>
    </Dialog>
  );
};
