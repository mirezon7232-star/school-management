// teacher_profile.js - teacher-এর profile popup আর ID card
// makeElement, addProfileSection, printElement - profile.js-এ আছে

let currentTeacherProfile = null;

async function openTeacherProfile(username) {
  try {
    const p = await api(API + "/teacher/profile?username=" + encodeURIComponent(username));
    currentTeacherProfile = p;

    $("teacherModalTitle").textContent = p.name;

    // বাম দিকে ID card আর print button
    const cardBox = $("teacherCardBox");
    cardBox.innerHTML = "";
    cardBox.append(buildTeacherCard(p));

    const actions = makeElement("div", "form-actions");
    const printButton = makeElement("button", "btn primary", "Print ID card");
    printButton.type = "button";
    printButton.onclick = function () {
      printElement(buildTeacherCard(currentTeacherProfile));
    };
    actions.append(printButton);
    cardBox.append(actions);

    showTeacherDetails(p);

    $("teacherModal").style.display = "flex";
    $("teacherModalClose").focus();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function closeTeacherProfile() {
  $("teacherModal").style.display = "none";
}

// student-এর ID card-এর মতোই, শুধু লেখা আলাদা
function buildTeacherCard(p) {
  const d = p.details;
  const card = makeElement("div", "id-card teacher-card");

  const top = makeElement("div", "id-card-top");
  top.append(makeElement("strong", "", SCHOOL_NAME));
  top.append(makeElement("span", "", "Teacher ID Card"));

  const middle = makeElement("div", "id-card-middle");
  const photo = makeElement("div", "id-card-photo", getInitials(p.name));
  const info = makeElement("div", "id-card-info");

  info.append(makeElement("div", "id-card-name", p.name));
  addCardLine(info, "Post", d.designation || "Teacher");
  addCardLine(info, "Subject", p.subject || "-");
  addCardLine(info, "Phone", d.phone || "-");
  addCardLine(info, "Blood", d.bloodGroup || "-");
  addCardLine(info, "Joined", d.joiningDate || "-");

  middle.append(photo, info);

  const bottom = makeElement("div", "id-card-bottom");
  bottom.append(makeElement("span", "", "Login: " + p.username));
  bottom.append(makeElement("span", "id-card-sign", "Head Teacher"));

  card.append(top, middle, bottom);
  return card;
}

function showTeacherDetails(p) {
  const box = $("teacherDetailsBox");
  box.innerHTML = "";
  const d = p.details;

  addProfileSection(box, "Teacher", [
    ["Name (Bangla)", d.nameBangla],
    ["Designation", d.designation],
    ["Subject", p.subject],
    ["Qualification", d.qualification],
    ["Phone", d.phone],
    ["Email", d.email],
    ["Gender", d.gender],
    ["Date of birth", d.dateOfBirth],
    ["Blood group", d.bloodGroup],
    ["Joining date", d.joiningDate],
    ["Address", d.address],
    ["Teacher ID (password)", p.username]
  ]);

  // সপ্তাহে কয়টা class
  const scheduleRows = [];
  for (let i = 0; i < p.schedule.length; i++) {
    const s = p.schedule[i];
    let classText = s.class;
    if (s.section) {
      classText = classText + " (" + s.section + ")";
    }
    scheduleRows.push([s.day + " " + s.start + "-" + s.end, s.subject + ", " + classText]);
  }
  if (scheduleRows.length === 0) {
    scheduleRows.push(["Classes per week", "None yet"]);
  }
  addProfileSection(box, "Weekly schedule (" + p.schedule.length + " classes)", scheduleRows);
}

$("teacherModalClose").addEventListener("click", closeTeacherProfile);

$("teacherModal").addEventListener("click", function (e) {
  if (e.target === $("teacherModal")) {
    closeTeacherProfile();
  }
});

document.addEventListener("keydown", function (e) {
  if (e.key === "Escape") {
    closeTeacherProfile();
  }
});
