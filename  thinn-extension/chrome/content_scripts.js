// ==========================================
// THINN – content_scripts.js
// Video Overlay Button (UX helper only)
// ==========================================

const seen = new WeakSet();

function inject(video) {
  if (seen.has(video)) return;
  seen.add(video);

  const r = video.getBoundingClientRect();
  if (r.width < 200 || r.height < 120) return;

  const btn = document.createElement("div");
  btn.textContent = "⬇️ THINN";

  Object.assign(btn.style, {
    position: "absolute",
    top: "10px",
    right: "10px",
    background: "rgba(15,15,15,0.95)",
    color: "#00eaff",
    border: "1px solid #00eaff",
    borderRadius: "6px",
    padding: "6px 10px",
    fontSize: "12px",
    fontWeight: "600",
    cursor: "pointer",
    zIndex: "2147483647",
  });

  btn.onclick = (e) => {
    e.stopPropagation();
    chrome.runtime.sendMessage({ action: "OPEN_THINN_PICKER" });
  };

  const parent = video.parentElement;
  if (!parent) return;

  if (getComputedStyle(parent).position === "static") {
    parent.style.position = "relative";
  }

  parent.appendChild(btn);
}

const obs = new MutationObserver(() => {
  document.querySelectorAll("video").forEach(inject);
});

obs.observe(document.documentElement, {
  childList: true,
  subtree: true,
});

// initial
document.querySelectorAll("video").forEach(inject);
