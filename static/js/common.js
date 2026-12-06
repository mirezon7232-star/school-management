

const API = "/api";

let students = [];     
let teachers = [];      
let currentUser = null; 


function $(id) {
  return document.getElementById(id);
}

function isAdmin() {
  return currentUser !== null && currentUser.role === "admin";
}


const CLASSES = [
  { name: "Class Six",   label: "Class 6" },
  { name: "Class Seven", label: "Class 7" },
  { name: "Class Eight", label: "Class 8" },
  { name: "Class Nine",  label: "Class 9" },
  { name: "Class Ten",   label: "Class 10" }
];

const SECTIONS = ["A", "B", "C"];

function fixClassName(name) {
  const text = String(name || "").toLowerCase().replace("class", "").trim();
  const numbers = ["6", "7", "8", "9", "10"];
  const words = ["six", "seven", "eight", "nine", "ten"];

  for (let i = 0; i < CLASSES.length; i++) {
    if (text === numbers[i] || text === words[i]) {
      return CLASSES[i].name;
    }
  }
  return name;
}

function classNumberLabel(name) {
  const fixed = fixClassName(name);

  for (let i = 0; i < CLASSES.length; i++) {
    if (CLASSES[i].name === fixed) {
      return CLASSES[i].label;
    }
  }
  return name;
}


function fillClassSelect(selectId, firstText) {
  const select = $(selectId);
  select.innerHTML = "";

  if (firstText) {
    select.add(new Option(firstText, ""));
  }
  for (let i = 0; i < CLASSES.length; i++) {
    select.add(new Option(CLASSES[i].label, CLASSES[i].name));
  }
}

function fillSectionSelect(selectId, firstText) {
  const select = $(selectId);
  select.innerHTML = "";

  if (firstText) {
    select.add(new Option(firstText, ""));
  }
  for (let i = 0; i < SECTIONS.length; i++) {
    select.add(new Option("Section " + SECTIONS[i], SECTIONS[i]));
  }
}


function monthName(month) {
  const names = ["January", "February", "March", "April", "May", "June",
    "July", "August", "September", "October", "November", "December"];

  const parts = month.split("-");
  const year = parts[0];
  const monthNumber = Number(parts[1]);

  return names[monthNumber - 1] + " " + year;
}


function thisMonthText() {
  return todayDate().slice(0, 7);
}


function loadTeacherParts() {
  showRoleParts(); // teacher_form.js
  loadSchedule();
}


function loadDashboardParts() {
  loadDashboard();
  renderStudentInfo();   
  loadPasswords();       
  loadAttendance();      
  loadMyAllAttendance(); 
  loadTeacherAttendance();   
  loadMyTeacherAttendance(); 
  loadClasses();

  fillStudentTools();
  loadAdmissions();
  loadGuardians();

  setupAttendanceReport();
  loadExamParts();

  loadAcademicYears();
  loadSections();
  loadGroups();
  loadSyllabus();
  loadMyRoutine();
  loadLibrary();
  loadNotices();
}


function showMessage(id, text, type) {
  if (!type) {
    type = "success";
  }

  const box = $(id);
  box.textContent = text;
  box.className = "message " + type;

  setTimeout(function () {
    box.className = "message";
    box.textContent = "";
  }, 5000);
}

async function api(url, options) {
  if (!options) {
    options = {};
  }
  options.credentials = "same-origin"; 

  const res = await fetch(url, options);

  if (!res.ok) {
    const text = await res.text();
    throw new Error(text.trim() || "Request failed (" + res.status + ")");
  }

  
  if (res.status === 204) {
    return null;
  }

  const type = res.headers.get("content-type") || "";
  if (type.includes("application/json")) {
    return res.json();
  }
  return null;
}


function jsonRequest(method, body) {
  return {
    method: method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  };
}


function setHead(id, columns) {
  const tr = document.createElement("tr");

  for (let i = 0; i < columns.length; i++) {
    const th = document.createElement("th");
    th.textContent = columns[i];
    tr.append(th);
  }

  $(id).replaceChildren(tr);
}


function textRow(values) {
  const tr = document.createElement("tr");

  for (let i = 0; i < values.length; i++) {
    const td = document.createElement("td");
    td.textContent = values[i];
    tr.append(td);
  }

  return tr;
}


function actionButton(label, onClick, danger) {
  const b = document.createElement("button");

  if (danger) {
    b.className = "btn danger";
  } else {
    b.className = "btn outline";
  }
  b.textContent = label;
  b.onclick = onClick;

  return b;
}


function emptyRow(columns, text) {
  const tr = document.createElement("tr");
  const td = document.createElement("td");

  td.colSpan = columns;
  td.textContent = text;
  tr.append(td);

  return tr;
}



function showCreds(title, username, password) {
  $("credTitle").textContent = title;
  $("credUser").textContent = username;
  $("credPass").textContent = password;
  $("credBox").style.display = "block";
  $("credBox").scrollIntoView({ behavior: "smooth", block: "center" });
}

function hideCreds() {
  $("credBox").style.display = "none";
  $("credUser").textContent = "";
  $("credPass").textContent = "";
}

async function copyCreds() {
  const text = "Username: " + $("credUser").textContent +
    "\nPassword: " + $("credPass").textContent;

  try {
    await navigator.clipboard.writeText(text);
    showMessage("dashMessage", "Copied.");
  } catch (err) {
    showMessage("dashMessage", "Could not copy. Please write the details down.", "error");
  }
}
