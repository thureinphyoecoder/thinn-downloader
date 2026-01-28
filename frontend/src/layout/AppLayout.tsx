import { Header } from "@/components/layout/Header";
import { Sidebar } from "@/components/layout/Sidebar";

type Props = {
  children: React.ReactNode;
};

export function AppLayout({ children }: Props) {
  return (
    <div className="flex h-screen w-full bg-[#0d0f14] text-slate-300 overflow-hidden">
      {/* Sidebar */}
      <Sidebar />

      {/* Main Area */}
      <div className="flex flex-1 flex-col min-w-0">
        <Header />

        {/* Page Content */}
        <main className="flex-1 min-w-0 overflow-hidden">{children}</main>
      </div>
    </div>
  );
}
