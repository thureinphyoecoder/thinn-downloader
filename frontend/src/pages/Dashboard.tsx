import { useDownloads } from "../hooks/useDownloads";
import { DownloadTable } from "../components/download/DownloadTable";

export default function Dashboard() {
  const { downloads } = useDownloads();

  return (
    // h-screen အစား h-full ကို သုံးပါ (ဒါမှ Header ရဲ့အောက်မှာ ကွက်တိဖြစ်မှာပါ)
    <div className="flex-1 flex flex-col h-full min-h-0 overflow-hidden bg-[#0b0d11]">
      {/* Container ကိုလည်း h-full ပေးပါ */}
      <div className="flex-1 px-8 pt-2 pb-6 h-full overflow-hidden">
        <div className="h-full bg-black/20 rounded-[2.5rem] border border-white/[0.03] overflow-hidden flex flex-col shadow-inner relative">
          {/* Table Area ကို နေရာအကုန်ယူခိုင်းမယ် */}
          <div className="flex-1 overflow-y-auto custom-scrollbar">
            <DownloadTable tasks={downloads} />
          </div>
        </div>
      </div>
    </div>
  );
}
