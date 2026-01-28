import { CheckCircle2, FolderOpen, X } from "lucide-react";
import { Dialog, DialogContent } from "../ui/dialog";
import { Button } from "../ui/button";

// Wails Backend ကနေ ဖိုင်တည်နေရာကို ဖွင့်ပေးမယ့် function (ဒါကို Go ဘက်မှာ ရေးထားဖို့လိုမယ်)
import { OpenFileLocation } from "../../../wailsjs/go/app/App";

export const SuccessModal = ({ open, onClose, fileName, filePath }: any) => {
  const handleOpenFolder = async () => {
    try {
      await OpenFileLocation(filePath); // Backend ကို လှမ်းခေါ်မယ်
      onClose();
    } catch (err) {
      console.error("Folder ဖွင့်လို့မရပါ:", err);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="bg-[#0b0d11] border-white/[0.05] rounded-[2rem] max-w-[380px] p-0 overflow-hidden outline-none">
        <div className="p-10 flex flex-col items-center text-center">
          {/* Success Animated Icon */}
          <div className="w-20 h-20 rounded-full bg-emerald-500/10 border border-emerald-500/20 flex items-center justify-center mb-6 relative">
            <div className="absolute inset-0 bg-emerald-500/20 blur-2xl rounded-full animate-pulse" />
            <CheckCircle2 className="text-emerald-500 relative" size={40} />
          </div>

          <h3 className="text-xl font-bold text-white mb-2">Download Success!</h3>
          <p className="text-slate-500 text-xs mb-8 leading-relaxed">
            <span className="text-emerald-400 font-bold">{fileName}</span> ကို အောင်မြင်စွာ
            ဒေါင်းလုဒ်ဆွဲပြီးပါပြီ။
          </p>

          <div className="flex flex-col w-full gap-3">
            <Button
              onClick={handleOpenFolder}
              className="bg-emerald-600 hover:bg-emerald-500 text-white h-12 rounded-xl font-bold text-xs gap-2"
            >
              <FolderOpen size={16} />
              OPEN FILE LOCATION
            </Button>

            <Button
              onClick={onClose}
              variant="ghost"
              className="text-slate-500 hover:text-white h-12 text-xs font-bold"
            >
              DONE
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
};
