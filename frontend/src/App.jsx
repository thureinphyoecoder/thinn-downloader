import { useEffect, useState } from "react";
import Dashboard from "@/pages/Dashboard";
import DownloadDialog from "./components/download/DownloadDialog";
import { AppLayout } from "@/layout/AppLayout";
import { EventsOn } from "../wailsjs/runtime";
import { GetWindowMode } from "../wailsjs/go/app/App"; // Backend က function ကို import လုပ်ပါ

function App() {
  const [dialog, setDialog] = useState(null);
  const [isDialogMode, setIsDialogMode] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Backend ဆီကနေ ဒါက dialog window လား၊ ပုံမှန် window လားဆိုတာ အရင်မေးမယ်
    GetWindowMode().then((res) => {
      if (res && res.isDialog) {
        setIsDialogMode(true);
        // Window အသစ်ဆိုရင် backend က ပို့ပေးတဲ့ URL ကို ယူမယ်
        setDialog({ url: res.url, format: "best" });
      }
      setLoading(false);
    });

    // Main window အတွက်ပဲ event နားထောင်မယ် (Main window မှာ Overlay မပြချင်ရင် ဒါကို ဖြုတ်ထားလို့ရပါတယ်)
    const off = EventsOn("dialog:open", (payload) => {
      // ဒီနေရာမှာဘာမှမလုပ်ပါနဲ့၊ ဘာလို့လဲဆိုတော့ ကျနော်တို့က window အသစ်ပဲ ခေါ်မှာမို့လို့ပါ
    });
    return () => off();
  }, []);

  if (loading) return null;

  // --- (A) Window အသစ် (Standalone Window) ဖြစ်နေခဲ့ရင် ---
  if (isDialogMode) {
    return (
      <main className="h-screen w-screen bg-[#08090a] overflow-hidden">
        <DownloadDialog
          dialogId="standalone-window"
          url={dialog?.url}
          active={true}
          isStandalone={true} // Window အပြည့်ယူခိုင်းမယ်
          onClose={() => {}} // Window ကို OS ကနေပဲ ပိတ်မှာဖြစ်လို့ function အလွတ်ထားနိုင်တယ်
        />
      </main>
    );
  }

  // --- (B) Main Window (Dashboard) ---
  return (
    <AppLayout>
      <Dashboard />
    </AppLayout>
  );
}

export default App;
