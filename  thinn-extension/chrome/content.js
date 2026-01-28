const BACKEND_URL = "http://127.0.0.1:8888";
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
    }
  } catch (e) {
    console.warn("⚠️ Backend offline.");
  }
}

function renderMenu(menu, info) {
  if (!info || !info.formats) {
    menu.innerHTML = `<div class="idm-item" style="color:#ff4444">Fetching qualities...</div>`;
    return;
  }

  menu.innerHTML = `<div class="idm-title">${info.title.substring(0, 30)}...</div>`;

  info.formats.forEach((f) => {
    const row = document.createElement("div");
    row.className = "idm-item";

    const size = f.filesize ? (f.filesize / 1048576).toFixed(1) + " MB" : "Check";
    row.innerHTML = `<span>${f.resolution || "Auto"} (${f.ext})</span> <b>${size}</b>`;

    row.onclick = async (e) => {
      e.stopPropagation();
      try {
        const res = await fetch(`${BACKEND_URL}/download`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            url: window.location.href,
            format: String(f.format_id),
            title: info.title,
          }),
        });
        if (res.ok) {
          menu.classList.remove("show");
        }
      } catch (err) {
        alert("Backend server error!");
      }
    };
    menu.appendChild(row);
  });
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
