// background.js (Firefox compatible - ပြင်ဆင်ပြီး အလုပ်လုပ်သေချာအောင်)

const mediaCache = new Map();

function getTabCache(tabId) {
  if (!mediaCache.has(tabId)) mediaCache.set(tabId, new Map());
  return mediaCache.get(tabId);
}

function isLikelyMedia(url, headers = []) {
  const lower = url.toLowerCase();
  if (lower.includes(".m3u8") || lower.includes("playlist.m3u8") || lower.includes("master.m3u8"))
    return "hls";
  if (lower.includes(".mpd")) return "dash";
  if (
    lower.includes(".mp4") ||
    lower.includes(".m4s") ||
    lower.includes(".ts") ||
    lower.includes(".webm")
  ) {
    return "video";
  }

  // Content-Type ကိုလည်း ပိုကြည့်ပါ
  for (const h of headers) {
    if (h.name.toLowerCase() === "content-type") {
      const ct = h.value.toLowerCase();
      if (ct.includes("mpegurl") || ct.includes("vnd.apple.mpegurl")) return "hls";
      if (ct.includes("dash+xml")) return "dash";
      if (ct.includes("mp4") || ct.includes("m4s") || ct.includes("video/")) return "video";
    }
  }
  return null;
}

function getSize(headers = []) {
  for (const h of headers) {
    if (h.name.toLowerCase() === "content-length") {
      const size = parseInt(h.value, 10);
      return isNaN(size) ? null : size;
    }
  }
  return null;
}

function getFilename(url, headers = []) {
  for (const h of headers) {
    if (h.name.toLowerCase() === "content-disposition") {
      const match = h.value.match(/filename\*?=(?:UTF-8'')?([^;]+)/i);
      if (match) return decodeURIComponent(match[1].trim().replace(/['"]/g, ""));
    }
  }
  try {
    const name = new URL(url).pathname.split("/").pop().split("?")[0];
    return decodeURIComponent(name) || "video";
  } catch {
    return "video";
  }
}

// webRequest listener
browser.webRequest.onHeadersReceived.addListener(
  (details) => {
    // ဖမ်းမိနိုင်တဲ့ URL တွေကို debug လုပ်ပါ
    if (
      details.url.includes(".m3u8") ||
      details.url.includes(".mpd") ||
      details.url.includes(".mp4") ||
      details.url.includes(".m4s") ||
      details.url.includes(".ts")
    ) {
      console.log("[THINN Debug] Possible video URL:", details.url);
      console.log(
        "[THINN Debug] Content-Type:",
        details.responseHeaders?.find((h) => h.name.toLowerCase() === "content-type")?.value ||
          "N/A"
      );
      console.log("[THINN Debug] Size:", getSize(details.responseHeaders) || "Unknown");
    }

    const type = isLikelyMedia(details.url, details.responseHeaders);
    if (!type) return;

    const cache = getTabCache(details.tabId);
    if (cache.has(details.url)) return;

    const size = getSize(details.responseHeaders);
    const filename = getFilename(details.url, details.responseHeaders);

    cache.set(details.url, {
      url: details.url,
      type,
      sizeBytes: size,
      filenameHint: filename,
      detectedAt: Date.now(),
      tabId: details.tabId,
    });

    // Badge update
    const count = cache.size;
    browser.action.setBadgeText({ text: count > 0 ? count.toString() : "", tabId: details.tabId });
    browser.action.setBadgeBackgroundColor({ color: "#e53935", tabId: details.tabId });
  },
  { urls: ["<all_urls>"] },
  ["blocking", "responseHeaders"]
);

// Tab cleanup
browser.tabs.onRemoved.addListener((tabId) => mediaCache.delete(tabId));
browser.tabs.onUpdated.addListener((tabId, change) => {
  if (change.status === "loading") mediaCache.delete(tabId);
});

// Message handler
browser.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  if (!sender.tab) return;
  const tabId = sender.tab.id;

  if (msg.action === "GET_SNIFFED_MEDIA") {
    const items = Array.from((mediaCache.get(tabId) || new Map()).values())
      // အခု စမ်းဖို့ filter ကို ခဏ ဖယ်ထားတယ်
      // .filter((item) => item.sizeBytes && item.sizeBytes > 500 * 1024)
      .sort((a, b) => (b.sizeBytes || 0) - (a.sizeBytes || 0));

    console.log("[THINN Debug] Items found for popup:", items.length, items);
    sendResponse({ items });
    return true;
  }

  if (msg.action === "OPEN_THINN_PICKER") {
    sendResponse({ success: true });
    return true;
  }
});
