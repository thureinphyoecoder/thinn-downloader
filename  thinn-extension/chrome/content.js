const BACKEND_URL = "http://127.0.0.1:16888";
let cachedVideoInfo = null;

function findVideoPlayer() {
  const ytPlayer = document.querySelector(".html5-video-player");
  if (ytPlayer) return ytPlayer;
  const video = document.querySelector("video");
  return video ? video.parentElement : null;
}

async function preFetchVideoData() {
  const currentUrl = window.location.href;
  try {
    const response = await fetch(`${BACKEND_URL}/info?url=${encodeURIComponent(currentUrl)}`);
    if (response.ok) {
      cachedVideoInfo = await response.json();
      console.log("✅ Video data cached.");
      const menu = document.querySelector("#idm-dropdown-list");
      if (menu && menu.classList.contains("show")) {
        renderMenu(menu, cachedVideoInfo);
      }
    }
  } catch (e) {
    console.warn("⚠️ Backend offline.");
  }
}

function renderMenu(menu, info) {
  // ၁။ Title ပြမယ်
  const title = info ? info.title : document.title || "YouTube Video";
  menu.innerHTML = `<div class="idm-title">${title.substring(0, 35)}...</div>`;

  // ၂။ ပုံသေ List (ဒါတွေက အမြဲတမ်း အရင်ပေါ်နေမယ်)
  const baseResolutions = [
    { label: "1080p", fid: "bestvideo[height<=1080]+bestaudio/best" },
    { label: "720p", fid: "bestvideo[height<=720]+bestaudio/best" },
    { label: "480p", fid: "bestvideo[height<=480]+bestaudio/best" },
    { label: "360p", fid: "bestvideo[height<=360]+bestaudio/best" },
  ];

  // Row ဆောက်တဲ့ Helper Function
  const addRow = (label, formatId, sizeText) => {
    const row = document.createElement("div");
    row.className = "idm-item";
    row.innerHTML = `<span>${label} (MP4)</span> <b>${sizeText}</b>`;

    row.onclick = async (e) => {
      e.stopPropagation();
      menu.classList.remove("show"); // ချက်ချင်းပိတ်မယ်
      console.log("🚀 Sending to backend:", formatId);

      try {
        const res = await fetch(`${BACKEND_URL}/download`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            url: window.location.href,
            format: formatId,
            title: title,
          }),
        });
        if (!res.ok) throw new Error("Server error");
      } catch (err) {
        console.error("❌ Fetch error:", err);
        alert("Backend offline သို့မဟုတ် Error တက်နေပါတယ်!");
      }
    };
    menu.appendChild(row);
  };

  // ၃။ Logic: Info မရှိသေးရင် Base တွေကိုပြ၊ ရှိရင် Info ထဲက အစုံကိုပြ
  if (!info || !info.formats) {
    // Fetch မပြီးသေးခင် အခြေခံ ၄ ခုကို အရင်ပြထားမယ်
    baseResolutions.forEach((b) => addRow(b.label, b.fid, "Ready"));

    const loader = document.createElement("div");
    loader.className = "idm-item loading-text";
    loader.style.fontSize = "10px";
    loader.style.color = "#aaa";
    loader.innerText = "Searching for more (4K/8K)...";
    menu.appendChild(loader);
  } else {
    // Fetch ပြီးသွားရင် တကယ့် Format အစုံကို Resolution အကြီးကနေ အသေး အစဉ်လိုက်ပြမယ်
    info.formats.forEach((f) => {
      const size = f.filesize ? (f.filesize / 1048576).toFixed(1) + " MB" : "Best Quality";
      addRow(f.resolution, f.format_id, size);
    });
  }
}

async function sendDownload(formatId, title) {
  try {
    await fetch(`${BACKEND_URL}/download`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        url: window.location.href,
        format: formatId,
        title: title,
      }),
    });
  } catch (err) {
    console.error("Download failed", err);
  }
}

function injectIDM() {
  const target = findVideoPlayer();
  if (target && !document.getElementById("idm-overlay-btn")) {
    const wrapper = document.createElement("div");
    wrapper.id = "idm-overlay-btn";
    wrapper.innerHTML = `
            <div id="idm-main-trigger">
                <img src="https://www.google.com/s2/favicons?domain=internetdownloadmanager.com&sz=32" width="14">
                <span>Download this video</span> <small>▼</small>
            </div>
            <div id="idm-dropdown-list"></div>
        `;

    const btn = wrapper.querySelector("#idm-main-trigger");
    const menu = wrapper.querySelector("#idm-dropdown-list");

    btn.onclick = (e) => {
      e.stopPropagation();
      const isShowing = menu.classList.contains("show");
      document.querySelectorAll("#idm-dropdown-list").forEach((m) => m.classList.remove("show"));

      if (!isShowing) {
        menu.classList.add("show");
        if (cachedVideoInfo) {
          renderMenu(menu, cachedVideoInfo);
        } else {
          preFetchVideoData().then(() => renderMenu(menu, cachedVideoInfo));
        }
      }
    };

    target.style.position =
      window.getComputedStyle(target).position === "static" ? "relative" : target.style.position;
    target.appendChild(wrapper);
    document.addEventListener("click", () => menu.classList.remove("show"));
  }
}

let lastUrl = location.href;
const observer = new MutationObserver(() => {
  if (location.href !== lastUrl) {
    lastUrl = location.href;
    cachedVideoInfo = null;
    preFetchVideoData();
  }
  injectIDM();
});

observer.observe(document.body, { childList: true, subtree: true });
preFetchVideoData();
injectIDM();
