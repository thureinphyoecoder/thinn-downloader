import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite"; // Tailwind v4 plugin ကို ပြန်ထည့်ပေးရပါမယ်
import { fileURLToPath } from "url";
import path from "path";

// __dirname ကို ESM မှာ သုံးလို့ရအောင် လုပ်ခြင်း
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(), // ဒါရှိမှ Tailwind အလုပ်လုပ်မှာပါ
  ],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"), // shadcn/ui အတွက် @ alias လိုအပ်ပါတယ်
    },
  },
});
