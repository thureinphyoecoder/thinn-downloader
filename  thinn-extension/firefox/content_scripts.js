// ==========================================
// THINN – content_scripts.js
// Video Button Injector (IDM-style)
// ==========================================

const injected = new WeakSet();

function injectButtonOnVideo(video) {
  if (injected.has(video)) return;
  injected.add(video);

  const rect = video.getBoundingClientRect();
  if (rect.width < 200 || rect.height < 120 || rect.width === 0 || rect.height === 0) return;

  const wrapper = document.createElement("div");
  wrapper.className = "__thinn_btn_wrapper";
  Object.assign(wrapper.style, {
    position: "absolute",
    top: "12px",
    right: "12px",
    zIndex: "2147483647",
    pointerEvents: "auto",
  });

  const btn = document.createElement("button");
  btn.textContent = "⬇️ THINN";
  Object.assign(btn.style, {
    background: "rgba(15,15,15,0.95)",
    color: "#00eaff",
    border: "1px solid #00eaff",
    borderRadius: "6px",
    padding: "6px 12px",
    cursor: "pointer",
    fontSize: "12px",
    fontWeight: "600",
    boxShadow: "0 2px 8px rgba(0,0,0,0.5)",
  });

  btn.onmouseenter = () => {
    btn.style.background = "#00eaff";
    btn.style.color = "#000";
  };
  btn.onmouseleave = () => {
    btn.style.background = "rgba(15,15,15,0.95)";
    btn.style.color = "#00eaff";
  };

  // content_scripts.js ထဲမှာ btn.onclick ကို ဒီလို ပြင်ပါ

  let panel = null; // floating panel ကို တစ်ခုတည်းပဲ ရှိအောင် ထိန်းမယ်

  btn.onclick = (e) => {
    e.preventDefault();
    e.stopPropagation();

    // အရင် panel ရှိရင် ဖယ်ပါ
    if (panel) {
      panel.remove();
      panel = null;
      return;
    }

    // background ကနေ ဗီဒီယို format တွေ ယူမယ်
    chrome.runtime.sendMessage({ action: "GET_SNIFFED_MEDIA" }, (res) => {
      if (chrome.runtime.lastError || !res?.items?.length) {
        console.error("[THINN Panel Error]", chrome.runtime.lastError.message);
        alert("No available formats detected for this video");
        return;
      }

      if (!res?.items?.length) {
        alert("No available formats detected for this video\n\nCheck console for debug info.");
        return;
      }

      // floating panel ဖန်တီးမယ်
      panel = document.createElement("div");
      Object.assign(panel.style, {
        position: "absolute",
        top: "50px", // ခလုတ်အောက်မှာ ပေါ်လာအောင်
        right: "12px",
        background: "rgba(15,15,15,0.95)",
        border: "1px solid #00eaff",
        borderRadius: "8px",
        padding: "12px",
        zIndex: "2147483648",
        maxWidth: "300px",
        boxShadow: "0 10px 30px rgba(0,0,0,0.7)",
        color: "#eee",
        backdropFilter: "blur(8px)",
      });

      const title = document.createElement("div");
      title.textContent = "Available Formats";
      title.style.fontWeight = "bold";
      title.style.marginBottom = "10px";
      title.style.color = "#00eaff";
      panel.appendChild(title);

      res.items.forEach((item) => {
        const itemDiv = document.createElement("div");
        itemDiv.style.padding = "8px";
        itemDiv.style.borderBottom = "1px solid rgba(255,255,255,0.1)";
        itemDiv.innerHTML = `
        <div style="font-weight: bold;">${item.filenameHint || item.type.toUpperCase()}</div>
        <div style="color: #4caf50;">${formatSize(item.sizeBytes) || "Unknown size"}</div>
        <button style="margin-top: 6px; background: #e53935; color: white; border: none; padding: 4px 10px; border-radius: 4px; cursor: pointer;">Download</button>
      `;

        itemDiv.querySelector("button").onclick = () => {
          chrome.downloads.download({
            url: item.url,
            filename: item.filenameHint,
            saveAs: true,
          });
        };

        panel.appendChild(itemDiv);
      });

      // ခလုတ်ရဲ့ parent ထဲ ထည့်မယ်
      wrapper.appendChild(panel);

      // အပြင်ဘက် နှိပ်ရင် panel ပျောက်အောင်
      const closePanel = (ev) => {
        if (!panel.contains(ev.target) && ev.target !== btn) {
          panel.remove();
          panel = null;
          document.removeEventListener("click", closePanel);
        }
      };
      document.addEventListener("click", closePanel);
    });
  };

  function formatSize(bytes) {
    if (!bytes) return "Unknown";
    const units = ["B", "KB", "MB", "GB"];
    let size = bytes;
    let i = 0;
    while (size >= 1024 && i < 3) {
      size /= 1024;
      i++;
    }
    return size.toFixed(1) + " " + units[i];
  }

  wrapper.appendChild(btn);
  if (video.parentElement) {
    video.parentElement.style.position = "relative";
    video.parentElement.appendChild(wrapper);
  }
}

const observer = new MutationObserver(() => {
  document.querySelectorAll("video").forEach(injectButtonOnVideo);
});

observer.observe(document.documentElement, { childList: true, subtree: true });

// Initial run
document.querySelectorAll("video").forEach(injectButtonOnVideo);
