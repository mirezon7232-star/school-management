
async function fillAdmissionClasses() {
  try {
    const names = await api(API + "/admission/classes");
    const select = $("apClass");

    select.innerHTML = "";
    select.add(new Option("Choose a class", ""));

    for (let i = 0; i < names.length; i++) {
      select.add(new Option(names[i], names[i]));
    }
  } catch (err) {
    
  }
}

fillAdmissionClasses();

$("applyForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  const application = {
    name: $("apName").value.trim(),
    class: $("apClass").value,
    gender: $("apGender").value,
    dateOfBirth: $("apDob").value,
    previousSchool: $("apPrevSchool").value.trim(),
    address: $("apAddress").value.trim(),
    guardianName: $("apGuardian").value.trim(),
    guardianInfo: {
      fatherName: $("apFather").value.trim(),
      motherName: $("apMother").value.trim(),
      phone: $("apGuardianPhone").value.trim()
    }
  };

  try {
    const result = await api(API + "/admission/apply", jsonRequest("POST", application));

    $("applyForm").reset();
    showMessage("applyMessage",
      "Application sent. Your application number is " + result.applicationId + ". Please keep it.");

  } catch (err) {
    showMessage("applyMessage", err.message, "error");
  }
});



async function loadAdmissions() {
  if (!isAdmin()) {
    return;
  }

  try {
    const status = $("admissionStatus").value;
    const list = await api(API + "/admissions?status=" + encodeURIComponent(status));

    setHead("admissionHead", ["NO.", "APPLIED", "NAME", "CLASS", "GUARDIAN", "PHONE", "STATUS", "ACTION"]);
    const body = $("admissionTable");
    body.innerHTML = "";

    if (list.length === 0) {
      body.append(emptyRow(8, "No applications here."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      const app = list[i];
      const tr = textRow([app.id, app.appliedOn, app.name, app.class, app.guardianName,
        app.guardianInfo.phone, app.status]);

      const td = document.createElement("td");

      if (app.status === "pending") {
        td.append(actionButton("Approve", function () { approveApplication(app); }));
        td.append(actionButton("Reject", function () { rejectApplication(app); }, true));
      } else if (app.status === "approved") {
        td.append(actionButton("Profile", function () { openProfile(app.studentId); }));
      } else {
        td.textContent = "-";
      }

      tr.append(td);
      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function nextRollFor(className) {
  let biggest = 0;

  for (let i = 0; i < students.length; i++) {
    const s = students[i];
    if (String(s.class).toLowerCase() === className.toLowerCase() && s.roll > biggest) {
      biggest = s.roll;
    }
  }

  return biggest + 1;
}

async function approveApplication(app) {
  const rollText = prompt("Roll number for " + app.name + " in " + app.class + ":", nextRollFor(app.class));
  if (rollText === null) {
    return; 
  }

  const section = prompt("Section (A, B or C):", "A");
  if (section === null) {
    return;
  }

  const regNo = prompt("Registration No (this will be the password):", "");
  if (regNo === null) {
    return;
  }

  try {
    const created = await api(API + "/admission/approve?id=" + app.id, jsonRequest("POST", {
      roll: Number(rollText),
      section: section.trim(),
      regNo: regNo.trim()
    }));

    showCreds("Admission approved: " + created.name, created.username, created.password);

    await loadStudents(); 

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function rejectApplication(app) {
  if (!confirm("Reject the application of " + app.name + "?")) {
    return;
  }

  try {
    await api(API + "/admission/reject?id=" + app.id, { method: "POST" });
    showMessage("dashMessage", "Application rejected.");
    loadAdmissions();
    loadDashboard();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("admissionStatus").addEventListener("change", loadAdmissions);
