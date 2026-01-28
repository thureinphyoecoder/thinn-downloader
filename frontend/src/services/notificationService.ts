import { OpenFileLocation } from "../../wailsjs/go/app/App";

export const notifyUser = async (title: string, message: string) => {
  if (!("Notification" in window)) return;

  // Permission စစ်မယ်၊ မရှိရင် တောင်းမယ်
  let permission = Notification.permission;
  if (permission === "default") {
    permission = await Notification.requestPermission();
  }

  if (permission === "granted") {
    new Notification(title, {
      body: message,
      icon: "/logo.png",
    });
  }
};

export const notifySuccess = async (fileName: string, filePath: string) => {
  if (!("Notification" in window)) return;

  let permission = Notification.permission;
  if (permission === "default") {
    permission = await Notification.requestPermission();
  }

  if (permission === "granted") {
    const notification = new Notification("Download Complete 🎉", {
      body: `${fileName} ကို ဒေါင်းလုဒ်ဆွဲပြီးပါပြီ။ ဖိုင်တည်နေရာကို ကြည့်ရန် နှိပ်ပါ။`,
      icon: "/logo.png",
    });

    notification.onclick = (e) => {
      e.preventDefault(); // Browser default behavior ကို တားမယ်
      window.focus();
      // Go Backend က OpenFileLocation ကို လှမ်းခေါ်မယ်
      OpenFileLocation(filePath).catch((err) => console.error("Folder ဖွင့်မရပါ:", err));
    };
  }
};
