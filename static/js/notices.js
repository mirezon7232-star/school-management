// notices.js - Notice board (school, exam, holiday)

let noticeFilter = "";

const NOTICE_TYPE_NAME = {
  school: "School notice",
  exam: "Exam notice",
  holiday: "Holiday"
};

// "2026-12-16" -> "16 Dec 2026"
function niceDate(date) {
  const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const parts = date.split("-");
  return Number(parts[2]) + " " + months[Number(parts[1]) - 1] + " " + parts[0];
}

// একটা notice-এর card
function makeNoticeCard(n, canDelete) {
  const card = makeElement("article", "notice-card notice-" + n.type);
  if (n.pinned) {
    card.classList.add("notice-pinned");
  }

  const top = makeElement("div", "notice-top");
  top.append(makeElement("span", "notice-type", NOTICE_TYPE_NAME[n.type]));
  if (n.pinned) {
    top.append(makeElement("span", "notice-pin", "Pinned"));
  }
  top.append(makeElement("span", "notice-date", niceDate(n.date)));
  card.append(top);

  card.append(makeElement("h4", "notice-title", n.title));

  // ছুটির তারিখ
  if (n.type === "holiday") {
    let when = niceDate(n.holidayFrom);
    if (n.holidayTo !== n.holidayFrom) {
      when = when + " to " + niceDate(n.holidayTo);
    }
    card.append(makeElement("div", "notice-when", "School closed: " + when)); // card-এর class "notice-holiday", তাই এখানে আলাদা নাম
  }

  if (n.body) {
    card.append(makeElement("p", "notice-body", n.body));
  }

  if (canDelete) {
    let who = "Everyone";
    if (n.audience === "students") {
      who = "Students and teachers";
    } else if (n.audience === "teachers") {
      who = "Teachers only";
    }

    const foot = makeElement("div", "notice-foot", "By " + n.postedBy + " · " + who);
    foot.append(actionButton("Remove", function () { removeNotice(n); }, true));
    card.append(foot);
  }

  return card;
}

// ---------- dashboard-এর notice board ----------

async function loadNotices() {
  try {
    let url = API + "/notices";
    if (noticeFilter !== "") {
      url = url + "?type=" + noticeFilter;
    }
    const list = await api(url);

    const box = $("noticeList");
    box.innerHTML = "";

    if (list.length === 0) {
      box.append(makeElement("p", "muted", "No notices here."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      box.append(makeNoticeCard(list[i], isAdmin()));
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// All / School / Exam / Holiday বাটন
const noticeTabs = document.querySelectorAll(".notice-tab");
for (let i = 0; i < noticeTabs.length; i++) {
  noticeTabs[i].addEventListener("click", function () {
    for (let j = 0; j < noticeTabs.length; j++) {
      noticeTabs[j].classList.remove("active");
    }
    noticeTabs[i].classList.add("active");
    noticeFilter = noticeTabs[i].dataset.type;
    loadNotices();
  });
}

async function removeNotice(n) {
  if (!confirm("Remove the notice '" + n.title + "'?")) {
    return;
  }

  try {
    await api(API + "/notices?id=" + n.id, { method: "DELETE" });
    loadNotices();
    loadPublicNotices();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// ---------- notice দেওয়া (admin) ----------

$("ntType").addEventListener("change", function () {
  const isHoliday = $("ntType").value === "holiday";
  const boxes = document.querySelectorAll(".nt-holiday");
  for (let i = 0; i < boxes.length; i++) {
    if (isHoliday) {
      boxes[i].style.display = "";
    } else {
      boxes[i].style.display = "none";
    }
  }
});

$("noticeForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/notices", jsonRequest("POST", {
      type: $("ntType").value,
      audience: $("ntAudience").value,
      title: $("ntTitle").value.trim(),
      body: $("ntBody").value.trim(),
      holidayFrom: $("ntFrom").value,
      holidayTo: $("ntTo").value,
      pinned: $("ntPinned").checked
    }));

    showMessage("dashMessage", "Notice posted.");
    $("ntTitle").value = "";
    $("ntBody").value = "";
    $("ntFrom").value = "";
    $("ntTo").value = "";
    $("ntPinned").checked = false;

    loadNotices();
    loadPublicNotices();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

// ---------- website-এর home page (login ছাড়া) ----------

async function loadPublicNotices() {
  const box = $("publicNoticeList");

  try {
    const list = await api(API + "/public-notices");
    box.innerHTML = "";

    if (list.length === 0) {
      box.append(makeElement("p", "muted", "No notices right now."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      box.append(makeNoticeCard(list[i], false));
    }

  } catch (err) {
    box.textContent = "";
  }
}

loadPublicNotices(); // page খুললেই
