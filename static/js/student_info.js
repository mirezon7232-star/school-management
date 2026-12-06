// student_info.js - "Students by Class" page (শুধু teacher আর admin)
// ধাপ ১: Class 6-10 এর ৫টা button
// ধাপ ২: Section A, B, C এর button
// ধাপ ৩: সেই section-এর student-দের তথ্য, roll অনুযায়ী
// (CLASSES, SECTIONS, fixClassName - common.js-এ আছে)

let chosenClass = "";   // যেমন "Class Eight"
let chosenSection = ""; // "A", "B" বা "C"

// এই class-এর (আর section দিলে সেই section-এর) student গুলো
function studentsOf(className, section) {
  const list = [];

  for (let i = 0; i < students.length; i++) {
    const s = students[i];
    if (fixClassName(s.class) !== className) {
      continue;
    }
    if (section !== "" && s.section !== section) {
      continue;
    }
    list.push(s);
  }
  return list;
}

// একটা বড় button: icon, নাম, নিচে ছোট লেখা
function makeInfoButton(icon, title, small, active, onClick) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "info-btn";
  if (active) {
    button.className = "info-btn active";
  }

  const iconSpan = document.createElement("span");
  iconSpan.className = "info-icon";
  iconSpan.textContent = icon;

  const titleText = document.createElement("strong");
  titleText.textContent = title;

  const smallText = document.createElement("small");
  smallText.textContent = small;

  button.append(iconSpan, titleText, smallText);
  button.onclick = onClick;
  return button;
}

function renderStudentInfo() {
  if (!isAdmin()) {
    return;
  }

  // ধাপ ১: class-এর ৫টা button
  const classBox = $("infoClassButtons");
  classBox.innerHTML = "";

  for (let i = 0; i < CLASSES.length; i++) {
    const c = CLASSES[i];
    const count = studentsOf(c.name, "").length;

    classBox.append(makeInfoButton("🏫", c.label, count + " students", c.name === chosenClass, function () {
      chosenClass = c.name;
      chosenSection = "";
      renderStudentInfo();
    }));
  }

  // class বাছাই না হলে section লুকানো, section বাছাই না হলে table লুকানো
  $("infoSectionStep").style.display = "none";
  $("infoTableStep").style.display = "none";
  if (chosenClass === "") {
    return;
  }

  // ধাপ ২: section A, B, C এর button
  $("infoSectionStep").style.display = "block";
  $("infoSectionTitle").textContent = classNumberLabel(chosenClass) + " - choose a section";

  const sectionBox = $("infoSectionButtons");
  sectionBox.innerHTML = "";

  for (let i = 0; i < SECTIONS.length; i++) {
    const sec = SECTIONS[i];
    const count = studentsOf(chosenClass, sec).length;

    sectionBox.append(makeInfoButton("👥", "Section " + sec, count + " students", sec === chosenSection, function () {
      chosenSection = sec;
      renderStudentInfo();
    }));
  }

  if (chosenSection === "") {
    return;
  }

  // ধাপ ৩: student-দের table
  $("infoTableStep").style.display = "block";
  showStudentInfoTable();
}

function showStudentInfoTable() {
  const list = studentsOf(chosenClass, chosenSection);

  // roll অনুযায়ী ছোট থেকে বড়
  list.sort(function (a, b) {
    return a.roll - b.roll;
  });

  $("infoTableTitle").textContent = classNumberLabel(chosenClass) + " · Section " +
    chosenSection + " (" + list.length + " students)";

  setHead("infoHead", ["ROLL", "NAME", "বাংলা নাম", "REG NO", "GENDER", "DATE OF BIRTH",
    "BLOOD", "RELIGION", "PHONE", "FATHER", "MOTHER", "ADDRESS", ""]);

  const body = $("infoTable");
  body.innerHTML = "";

  if (list.length === 0) {
    body.append(emptyRow(13, "No students in this section yet."));
    return;
  }

  for (let i = 0; i < list.length; i++) {
    const s = list[i];
    const g = s.guardianInfo || {};

    const tr = textRow([
      s.roll, s.name, s.nameBangla || "—", s.regNo || "—", s.gender || "—",
      s.dateOfBirth || "—", s.bloodGroup || "—", s.religion || "—", s.phone || "—",
      g.fatherName || "—", g.motherName || "—", s.address || "—"
    ]);

    const td = document.createElement("td");
    td.append(actionButton("Profile", function () { openProfile(s.id); }));
    tr.append(td);

    body.append(tr);
  }
}
