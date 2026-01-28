chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
  chrome.runtime.sendMessage({ action: "GET_MEDIA", tabId: tabs[0].id }, (response) => {
    const list = document.getElementById("list");
    if (response.items.length === 0) {
      list.innerHTML = "No videos detected yet. Try playing the video.";
      return;
    }
    response.items.forEach((item) => {
      const div = document.createElement("div");
      div.style =
        "border-bottom:1px solid #ccc; padding:5px; display:flex; justify-content:space-between;";
      div.innerHTML = `
        <span><b>${item.quality}</b> (${item.type})</span>
        <button onclick="window.open('${item.url}')">Download</button>
      `;
      list.appendChild(div);
    });
  });
});
