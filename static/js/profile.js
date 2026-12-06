// profile.js - student profile popup, ID card আর print

// ID card-এর উপরে স্কুলের নাম - নিজের স্কুলের নাম এখানে লিখবে
const SCHOOL_NAME = "Bimanbandar High School, Jashore"; // report card, ID card-এ দেখায়

let currentProfile = null;

// ছোট helper: element বানিয়ে class আর লেখা বসায়
function makeElement(tag, className, text) {
  const el = document.createElement(tag);
  if (className) {
    el.className = className;
  }
  if (text !== undefined && text !== null) {
    el.textContent = String(text);
  }
  return el;
}

// Student ID: ভর্তির বছর + 4 অঙ্কের id, যেমন 2026-0007
function studentCode(s) {
  let year = String(new Date().getFullYear());
  if (s.admissionDate) {
    year = s.admissionDate.slice(0, 4);
  }

  let id = String(s.id);
  while (id.length < 4) {
    id = "0" + id;
  }

  return year + "-" + id;
}

// "Rahim Uddin" -> "RU" (ছবির জায়গায় দেখাই)
function getInitials(name) {
  const words = name.trim().split(" ");
  let initials = "";

  for (let i = 0; i < words.length && initials.length < 2; i++) {
    if (words[i] !== "") {
      initials = initials + words[i][0].toUpperCase();
    }
  }
  return initials;
}

async function openProfile(id) {
  try {
    const profile = await api(API + "/student/profile?id=" + encodeURIComponent(id));
    currentProfile = profile;

    $("profileTitle").textContent = profile.student.name;

    const cardBox = $("idCardBox");
    cardBox.innerHTML = "";
    cardBox.append(buildIdCard(profile.student));

    showProfileDetails(profile);

    $("profileModal").style.display = "flex";
    $("profileClose").focus();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// student নিজে "View my profile" চাপলে
function openMyProfile() {
  for (let i = 0; i < students.length; i++) {
    if (students[i].own) {
      openProfile(students[i].id);
      return;
    }
  }
  showMessage("dashMessage", "No student record is linked to this account.", "error");
}

function closeProfile() {
  $("profileModal").style.display = "none";
}

// ---------- ID card ----------

function buildIdCard(s) {
  const card = makeElement("div", "id-card");

  // উপরের নীল অংশ
  const top = makeElement("div", "id-card-top");
  top.append(makeElement("strong", "", SCHOOL_NAME));
  top.append(makeElement("span", "", "Student ID Card"));

  // মাঝের অংশ: ছবি + তথ্য
  const middle = makeElement("div", "id-card-middle");
  const photo = makeElement("div", "id-card-photo", getInitials(s.name));
  const info = makeElement("div", "id-card-info");

  info.append(makeElement("div", "id-card-name", s.name));
  addCardLine(info, "ID", studentCode(s));
  addCardLine(info, "Class", classWithSection(s));
  addCardLine(info, "Roll", s.roll);
  addCardLine(info, "Blood", s.bloodGroup || "-");

  let guardianPhone = "-";
  if (s.guardianInfo && s.guardianInfo.phone) {
    guardianPhone = s.guardianInfo.phone;
  }
  addCardLine(info, "Guardian", guardianPhone);

  middle.append(photo, info);

  // নিচের অংশ
  const bottom = makeElement("div", "id-card-bottom");
  bottom.append(makeElement("span", "", "Valid till 31 Dec " + new Date().getFullYear()));
  bottom.append(makeElement("span", "id-card-sign", "Head Teacher"));

  card.append(top, middle, bottom);
  return card;
}

function addCardLine(box, label, value) {
  const line = makeElement("div", "id-card-line");
  line.append(makeElement("span", "", label));
  line.append(makeElement("b", "", value));
  box.append(line);
}

// ---------- Profile-এর তথ্য ----------

function showProfileDetails(p) {
  const box = $("profileDetails");
  box.innerHTML = "";

  const s = p.student;
  let g = s.guardianInfo;
  if (!g) {
    g = {};
  }

  addProfileSection(box, "Student", [
    ["Student ID", studentCode(s)],
    ["Reg No", s.regNo],
    ["Name (Bangla)", s.nameBangla],
    ["Class", classWithSection(s)],
    ["Roll", s.roll],
    ["Gender", s.gender],
    ["Date of birth", s.dateOfBirth],
    ["Blood group", s.bloodGroup],
    ["Religion", s.religion],
    ["Phone", s.phone],
    ["Address", s.address],
    ["Admission date", s.admissionDate],
    ["Login username", s.username]
  ]);

  addProfileSection(box, "Guardian", [
    ["Guardian", s.guardian],
    ["Relation", g.relation],
    ["Phone", g.phone],
    ["Occupation", g.occupation],
    ["Father", g.fatherName],
    ["Mother", g.motherName]
  ]);

  const a = p.attendance;
  addProfileSection(box, "Attendance", [
    ["Days counted", a.days],
    ["Present", a.present],
    ["Late", a.late],
    ["Absent", a.absent],
    ["Attendance rate", a.percent + "%"]
  ]);
}

// একটা শিরোনাম আর তার নিচে "label - value" লাইন গুলো
function addProfileSection(box, title, rows) {
  box.append(makeElement("h4", "form-subtitle", title));

  const ul = makeElement("ul", "fee-lines");

  for (let i = 0; i < rows.length; i++) {
    const label = rows[i][0];
    let value = rows[i][1];

    const li = document.createElement("li");
    li.append(makeElement("span", "", label));

    if (value instanceof Element) {
      li.append(value); // Paid/Due tag
    } else {
      if (value === undefined || value === null || value === "") {
        value = "-";
      }
      li.append(makeElement("b", "", value));
    }

    ul.append(li);
  }

  box.append(ul);
}

// ---------- Print ----------

// যেকোনো element কাগজে print করা (ID card, TC দুই জায়গায় লাগে)
function printElement(element) {
  const area = $("printArea");
  area.innerHTML = "";
  area.append(element);

  document.body.classList.add("printing");
  window.print();
  document.body.classList.remove("printing");
}

$("printIdCard").addEventListener("click", function () {
  if (currentProfile) {
    printElement(buildIdCard(currentProfile.student));
  }
});

$("profileClose").addEventListener("click", closeProfile);

// popup-এর বাইরে click করলে বন্ধ
$("profileModal").addEventListener("click", function (e) {
  if (e.target === $("profileModal")) {
    closeProfile();
  }
});

// Esc চাপলে বন্ধ
document.addEventListener("keydown", function (e) {
  if (e.key === "Escape") {
    closeProfile();
  }
});
