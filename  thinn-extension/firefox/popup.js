// popup.js (Firefox မှာလည်း ဒီအတိုင်း သုံးပါ)

function formatSize(bytes) {
  if (!bytes) return "Unknown size";
  const units = ["B", "KB", "MB", "GB"];
  let size = bytes;
  let i = 0;
  while (size >= 1024 && i < 3) {
    size /= 1024;
    i++;
  }
  return size.toFixed(1) + " " + units[i];
}

chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
  const tabId = tabs[0].id;
  chrome.runtime.sendMessage({ action: "GET_SNIFFED_MEDIA" }, (res) => {
    const list = document.getElementById("list");
    list.innerHTML = "";

    if (!res || !res.items || res.items.length === 0) {
      list.innerHTML = '<div class="empty">No videos detected on this page</div>';
      return;
    }

    res.items.forEach((item) => {
      const div = document.createElement("div");
      div.className = "item";
      div.innerHTML = `
        <div class="name">${item.filenameHint || "Video"}</div>
        <div class="size">${formatSize(item.sizeBytes)}</div>
        <div class="meta">${item.type.toUpperCase()} • ${new Date(item.detectedAt).toLocaleString()}</div>
        <button>Download</button>
      `;
      div.querySelector("button").onclick = () => {
        chrome.downloads.download({
          url: item.url,
          filename: item.filenameHint,
          saveAs: true,
        });
      };
      list.appendChild(div);
    });
  });
});
