// background.js ထဲမှာ
chrome.downloads.onCreated.addListener((item) => {
  chrome.downloads.cancel(item.id, () => {
    chrome.downloads.erase({ id: item.id });
  });

  const isYouTube = item.url.includes("youtube.com") || item.url.includes("youtu.be");

  fetch("http://127.0.0.1:16888/download", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      url: item.url,
      format: isYouTube ? "best" : "", // YouTube ဆိုရင် best လို့ ပို့မယ်
    }),
  });
});

// ၂။ အကယ်၍ onCreated က လွတ်သွားရင် filename သတ်မှတ်တဲ့အဆင့်မှာ ထပ်သတ်မယ်
chrome.downloads.onDeterminingFilename.addListener((item, suggest) => {
  chrome.downloads.cancel(item.id);
  return true; // listener ကို ရပ်မယ်
});

async function sendToThinn(url) {
  try {
    const response = await fetch("http://127.0.0.1:16888/download", {
      method: "POST",
      // mode: "no-cors" ကို ဖြုတ်လိုက်ပါ (CORS header တွေ backend မှာ ပါပြီးသားမို့)
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url: url, format: "best" }),
    });

    if (!response.ok) throw new Error("Server down");
    console.log("✅ Sent to THINN");
  } catch (e) {
    // 💡 Error ကို အသေးစိတ် ကြည့်ရအောင် e ကို log ထုတ်မယ်
    console.error("❌ THINN App offline. Reason:", e.message);
  }
}
