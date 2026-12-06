// menu.js - login করার পরে: ⋮ menu, option button, page বদলানো, আমার ছবি আর তথ্য

// সব option-এর list
// page  = dashboard_page.html-এর <div id="page-...">
// who   = কে দেখবে: "all" সবাই, "admin" teacher আর admin,
//         "owner" শুধু main admin (rezon, faisal), "teacher" শুধু teacher,
//         "student" শুধু student
const MENU = [
  { page: "home",         icon: "🏠", title: "Home",              who: "all",     color: "#0b3a8c" },
  { page: "overview",     icon: "📊", title: "Dashboard",         who: "admin",   color: "#2563eb" },
  { page: "myinfo",       icon: "🪪", title: "My Information",    who: "student", color: "#0891b2" },
  { page: "notices",      icon: "📢", title: "Notice Board",      who: "all",     color: "#7c3aed" },
  { page: "student-add",  icon: "➕", title: "Add Student",       who: "admin",   color: "#16a34a" },
  { page: "students",     icon: "🎓", title: "Students",          who: "admin",   color: "#0b3a8c" },
  { page: "student-info", icon: "🗂️", title: "Students by Class", who: "admin",   color: "#0e7490" },
  { page: "passwords",    icon: "🔐", title: "Passwords",         who: "owner",   color: "#334155" },
  { page: "admission",    icon: "📝", title: "Admission",         who: "admin",   color: "#ea580c" },
  { page: "guardians",    icon: "👪", title: "Guardians",         who: "admin",   color: "#db2777" },
  { page: "teachers",     icon: "👨‍🏫", title: "Teachers",          who: "all",     color: "#0d9488" },
  { page: "schedule",     icon: "🗓️", title: "Teacher Schedule",  who: "admin",   color: "#9333ea" },
  { page: "attendance",   icon: "✅", title: "Attendance",        who: "all",     color: "#16a34a" },
  { page: "teacher-att",  icon: "🕘", title: "Teacher Attendance", who: "owner",  color: "#4f46e5" },
  { page: "my-att",       icon: "🕘", title: "My Attendance",     who: "teacher", color: "#4f46e5" },
  { page: "exams",        icon: "🏆", title: "Exam & Result",     who: "all",     color: "#dc2626" },
  { page: "classes",      icon: "🏫", title: "Class & Routine",   who: "all",     color: "#2563eb" },
  { page: "library",      icon: "📚", title: "Library",           who: "all",     color: "#7c2d12" },
  { page: "password",     icon: "🔑", title: "Change Password",   who: "all",     color: "#334155" }
];

// এই user এই option দেখতে পারবে কিনা
function canSee(item) {
  if (item.who === "all") {
    return true;
  }
  if (item.who === "admin") {
    return isAdmin();
  }
  if (item.who === "owner") {
    return isAdmin() && currentUser.owner === true;
  }
  if (item.who === "teacher") {
    return isAdmin() && !currentUser.owner;
  }
  if (item.who === "student") {
    return !isAdmin();
  }
  return false;
}

// page-এর নাম দিয়ে MENU থেকে খোঁজা
function findMenuItem(page) {
  for (let i = 0; i < MENU.length; i++) {
    if (MENU[i].page === page) {
      return MENU[i];
    }
  }
  return null;
}

// icon আর লেখা সহ একটা button
// className: "db-menu-item" (⋮ menu-র লাইন) বা "key-btn" (home-এর বড় button)
function makeOptionButton(item, className, iconClass, textClass) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;

  const icon = document.createElement("span");
  icon.className = iconClass;
  icon.textContent = item.icon;
  icon.style.background = item.color;

  const text = document.createElement("span");
  text.className = textClass;
  text.textContent = item.title;

  button.append(icon, text);
  button.onclick = function () {
    openPage(item.page);
  };
  return button;
}

// ⋮ menu আর home-এর icon button বানানো
function buildMenu() {
  const menu = $("dbMenu");
  const grid = $("keyGrid");

  menu.innerHTML = "";
  grid.innerHTML = "";

  for (let i = 0; i < MENU.length; i++) {
    const item = MENU[i];

    if (!canSee(item)) {
      continue;
    }

    // ⋮ menu-র একটা লাইন
    menu.append(makeOptionButton(item, "db-menu-item", "mi-icon", "mi-text"));

    // home-এর বড় button (Home নিজে বাদে)
    if (item.page !== "home") {
      grid.append(makeOptionButton(item, "key-btn", "key-icon", "key-text"));
    }
  }

  // সবশেষে Logout
  const logoutItem = { page: "", icon: "⏻", title: "Log out", color: "#dc2626" };
  const logoutButton = makeOptionButton(logoutItem, "db-menu-item logout", "mi-icon", "mi-text");
  logoutButton.onclick = logout;
  menu.append(logoutButton);
}

// একটা page দেখানো, বাকি সব লুকানো
function openPage(name) {
  let item = findMenuItem(name);

  if (item === null || !canSee(item)) {
    name = "home";
    item = findMenuItem("home");
  }

  const pages = document.querySelectorAll("#dashboard .page");
  for (let i = 0; i < pages.length; i++) {
    if (pages[i].id === "page-" + name) {
      pages[i].classList.add("show");
    } else {
      pages[i].classList.remove("show");
    }
  }

  // home-এ Back button লাগে না
  if (name === "home") {
    $("pageBar").style.display = "none";
  } else {
    $("pageBar").style.display = "flex";
  }
  $("pageTitle").textContent = item.icon + "  " + item.title;

  closeMenu();
  window.scrollTo(0, 0);
}

// ⋮ চাপলে menu খোলা/বন্ধ
function toggleMenu(event) {
  event.stopPropagation(); // নিচের "বাইরে click" যেন সাথে সাথে বন্ধ না করে
  $("dbMenu").classList.toggle("open");
}

function closeMenu() {
  $("dbMenu").classList.remove("open");
}

// menu-র বাইরে click করলে বন্ধ
document.addEventListener("click", function (event) {
  if (!$("dbMenu").contains(event.target)) {
    closeMenu();
  }
});

// ---------- আমার ছবি আর তথ্য ----------

function showPhoto() {
  const url = "/api/photo?t=" + Date.now(); // t দিলে পুরান ছবি cache থেকে আসে না

  const big = $("profilePhoto");
  const small = $("topPhoto");

  // ছবি থাকলে ছবি, না থাকলে নামের প্রথম অক্ষর
  big.onload = function () {
    big.style.display = "block";
    $("profileInitials").style.display = "none";
  };
  big.onerror = function () {
    big.style.display = "none";
    $("profileInitials").style.display = "grid";
  };
  small.onload = function () {
    small.style.display = "block";
  };
  small.onerror = function () {
    small.style.display = "none";
  };

  big.src = url;
  small.src = url;
}

function renderProfile() {
  $("profileName").textContent = currentUser.name;
  $("profileInitials").textContent = getInitials(currentUser.name); // profile.js-এ আছে

  const rows = []; // [লেখা, মান]

  if (isAdmin() && currentUser.owner) {
    rows.push(["Username", currentUser.username]);
    rows.push(["Students", students.length]);
    rows.push(["Teachers", teachers.length]);

  } else if (isAdmin()) {
    rows.push(["Teacher ID", currentUser.username]);
    for (let i = 0; i < teachers.length; i++) {
      if (teachers[i].username === currentUser.username && teachers[i].subject) {
        rows.push(["Subject", teachers[i].subject]);
      }
    }
    rows.push(["Students", students.length]);

  } else {
    let me = null;
    for (let i = 0; i < students.length; i++) {
      if (students[i].own) {
        me = students[i];
      }
    }

    if (me !== null) {
      rows.push(["Reg No", me.regNo]);
      rows.push(["Class", me.class]);
      rows.push(["Roll", me.roll]);
      rows.push(["Section", me.section]);
      rows.push(["Guardian", me.guardian]);
      rows.push(["Phone", me.phone]);
      rows.push(["Blood group", me.bloodGroup]);
      rows.push(["নাম", me.nameBangla]);
    }
  }

  const box = $("profileInfo");
  box.innerHTML = "";

  for (let i = 0; i < rows.length; i++) {
    // খালি থাকলে দেখাই না
    if (rows[i][1] === undefined || rows[i][1] === "") {
      continue;
    }

    const div = document.createElement("div");
    const label = document.createElement("span");
    const value = document.createElement("strong");

    label.textContent = rows[i][0];
    value.textContent = rows[i][1];

    div.append(label, value);
    box.append(div);
  }

  showPhoto();
}

// 📷 চেপে ছবি বদলানো
$("photoInput").addEventListener("change", async function () {
  const file = $("photoInput").files[0];
  if (!file) {
    return;
  }

  if (file.size > 2 * 1024 * 1024) {
    showMessage("dashMessage", "Photo must be smaller than 2 MB.", "error");
    return;
  }

  const form = new FormData();
  form.append("photo", file);

  try {
    await api(API + "/photo", { method: "POST", body: form });
    showMessage("dashMessage", "Photo updated.");
    showPhoto();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }

  $("photoInput").value = "";
});
