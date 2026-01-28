// ==========================================
// THINN – content.js
// Floating Badge (THINN • N)
// ==========================================

let badge = null;
let lastCount = -1;

function createBadge() {
  if (badge) return badge;

  badge = document.createElement("div");
  badge.id = "__thinn_badge";
  Object.assign(badge.style, {
    position: "fixed",
    top: "120px",
    right: "16px",
    background: "#0f0f0f",
    color: "#00eaff",
    border: "1px solid rgba(0,234,255,0.5)",
    borderRadius: "8px",
    padding: "8px 14px",
    fontSize: "13px",
    fontWeight: "600",
    cursor: "pointer",
    zIndex: "9999999",
    boxShadow: "0 10px 25px rgba(0,0,0,.7)",
    opacity: "0.92",
    transition: "all 0.3s ease",
    userSelect: "none",
  });

  badge.onclick = () => {
    chrome.runtime.sendMessage({ action: "OPEN_THINN_PICKER" });
  };

  document.body.appendChild(badge);
  return badge;
}

function updateBadge(count) {
  const b = createBadge();

  if (count <= 0) {
    b.style.display = "none";
    return;
  }

  b.style.display = "block";
  b.textContent = `THINN • ${count}`;
  b.style.opacity = "1";
}

function checkCount() {
  chrome.runtime.sendMessage({ action: "GET_SNIFFED_MEDIA" }, (res) => {
    // အရေးကြီး: error ရှိရင် ဆက်မလုပ်ပါနဲ့
    if (chrome.runtime.lastError) {
      console.warn("[THINN] Runtime error:", chrome.runtime.lastError.message);
      return;
    }

    const count = res?.items?.length || 0;

    if (count !== lastCount) {
      lastCount = count;
      updateBadge(count);
    }
  });
}

// Initial + polling
setTimeout(checkCount, 800);
setInterval(checkCount, 1500);
