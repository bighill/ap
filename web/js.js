(function () {
  "use strict";

  var listEl = document.getElementById("list");
  var controlsEl = document.getElementById("controls");
  var showVisibleBtn = document.getElementById("show-visible");
  var showHiddenBtn = document.getElementById("show-hidden");
  var showImagesEl = document.getElementById("show-images");

  var viewMode = "visible"; // 'visible' | 'hidden'
  var showImages = true;
  var currentArticles = [];

  function formatDate(ms) {
    if (ms == null || ms === 0) {
      return "";
    }
    try {
      return new Date(ms).toLocaleString(undefined, {
        dateStyle: "medium",
        timeStyle: "short",
      });
    } catch (_) {
      return "";
    }
  }

  function updateCounts() {
    fetch("/articles/count", { headers: { Accept: "application/json" } })
      .then(function (res) {
        if (!res.ok) throw new Error("HTTP " + res.status);
        return res.json();
      })
      .then(function (data) {
        var hidden = data.hidden || 0;
        var visible = data.visible || 0;
        showVisibleBtn.textContent = visible + " visible";
        showHiddenBtn.textContent = hidden + " hidden";
        controlsEl.hidden = false;
      })
      .catch(function () {
        showVisibleBtn.textContent = "";
        showHiddenBtn.textContent = "";
      });
  }

  function removeArticle(li) {
    li.style.height = li.offsetHeight + "px";
    void li.offsetHeight;
    li.classList.add("is-removing");
    li.style.height = "0";
    var done = false;
    function finish() {
      if (done) return;
      done = true;
      if (li.parentNode) li.parentNode.removeChild(li);
      if (!listEl.children.length) {
        listEl.hidden = true;
      }
    }
    li.addEventListener("transitionend", function (e) {
      if (e.propertyName !== "height") return;
      finish();
    });
    setTimeout(finish, 300);
  }

  function applyShowImages(show) {
    showImages = show;
    if (showImagesEl) {
      showImagesEl.checked = show;
    }
  }

  function loadShowImages() {
    return fetch("/settings/images", { headers: { Accept: "application/json" } })
      .then(function (res) {
        if (!res.ok) throw new Error("HTTP " + res.status);
        return res.json();
      })
      .then(function (data) {
        if (data && typeof data.show_images === "boolean") {
          applyShowImages(data.show_images);
        }
      });
  }

  function setArticleUrl(el, url) {
    el.href = url || "#";
    el.target = "_blank";
    el.rel = "noopener noreferrer";
  }

  function render(articles) {
    currentArticles = articles;
    listEl.innerHTML = "";
    if (!articles || !articles.length) {
      currentArticles = [];
      listEl.hidden = true;
      return;
    }

    listEl.hidden = false;

    articles.forEach(function (a) {
      var li = document.createElement("li");
      li.className = "article-card";
      li.dataset.url = a.url;

      li.addEventListener("click", function (event) {
        if (event.target.closest("a, button")) return;
        if (a.url) {
          window.open(a.url, "_blank", "noopener,noreferrer");
        }
      });

      var title = document.createElement("a");
      title.className = "title";
      setArticleUrl(title, a.url);
      title.textContent = a.title || "(no title)";
      li.appendChild(title);

      var posted = formatDate(a.posted_at);
      if (posted) {
        var meta = document.createElement("p");
        meta.className = "article-meta";
        meta.textContent = "Posted " + posted;
        li.appendChild(meta);
      }

      if (a.blurb) {
        var blurb = document.createElement("p");
        blurb.className = "article-blurb";
        blurb.textContent = a.blurb;
        li.appendChild(blurb);
      }

      if (showImages && a.image_url) {
        var imgLink = document.createElement("a");
        setArticleUrl(imgLink, a.url);
        imgLink.className = "thumb-link";
        imgLink.tabIndex = -1;
        imgLink.setAttribute("aria-hidden", "true");
        var img = document.createElement("img");
        img.className = "article-thumb";
        img.src = a.image_url;
        img.alt = "";
        img.loading = "lazy";
        imgLink.appendChild(img);
        li.appendChild(imgLink);
      }

      var actionBtn = document.createElement("button");
      actionBtn.type = "button";
      if (viewMode === "hidden") {
        actionBtn.className = "unhide-btn";
        actionBtn.textContent = "Unhide";
      } else {
        actionBtn.className = "hide-btn";
        actionBtn.textContent = "Hide";
      }

      actionBtn.addEventListener("click", function () {
        var url = a.url;
        var endpoint = viewMode === "hidden" ? "/articles/unhide" : "/articles/hide";
        fetch(endpoint, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ url: url }),
        })
          .then(function (res) {
            if (!res.ok) throw new Error("HTTP " + res.status);
            removeArticle(li);
            updateCounts();
          })
          .catch(function (err) {
            console.error("Failed to update article:", err.message || String(err));
          });
      });

      li.appendChild(actionBtn);
      listEl.appendChild(li);
    });
  }

  function load() {
    listEl.hidden = true;

    var url = viewMode === "hidden" ? "/articles?hidden=1" : "/articles";
    fetch(url, { headers: { Accept: "application/json" } })
      .then(function (res) {
        if (!res.ok) throw new Error("HTTP " + res.status);
        return res.json();
      })
      .then(function (data) {
        if (!Array.isArray(data)) throw new Error("Invalid response");
        render(data);
        updateCounts();
      })
      .catch(function (err) {
        console.error("Could not load articles:", err.message || String(err));
        listEl.hidden = true;
      });
  }

  function setActiveView() {
    showVisibleBtn.classList.toggle("is-active", viewMode === "visible");
    showHiddenBtn.classList.toggle("is-active", viewMode === "hidden");
  }

  showVisibleBtn.addEventListener("click", function () {
    if (viewMode === "visible") return;
    viewMode = "visible";
    setActiveView();
    load();
  });

  showHiddenBtn.addEventListener("click", function () {
    if (viewMode === "hidden") return;
    viewMode = "hidden";
    setActiveView();
    load();
  });

  setActiveView();

  showImagesEl.addEventListener("change", function () {
    var newVal = showImagesEl.checked;
    fetch("/settings/images", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ show_images: newVal }),
    })
      .then(function (res) {
        if (!res.ok) throw new Error("HTTP " + res.status);
        applyShowImages(newVal);
        render(currentArticles);
      })
      .catch(function (err) {
        console.error("Failed to update images setting:", err.message || String(err));
        applyShowImages(!newVal);
      });
  });

  loadShowImages().then(load).catch(load);

  if ("serviceWorker" in navigator) {
    window.addEventListener("load", function () {
      navigator.serviceWorker.register("/sw.js").catch(function (err) {
        console.error("Service worker registration failed:", err);
      });
    });
  }
})();
