// teacher_list.js - teacher-দের list, teacher যোগ / বাদ, password reset

async function loadTeachers() {
  try {
    teachers = await api(API + "/teachers");

    renderTeachers();
    loadDashboard();    // teacher-এর সংখ্যা update
    loadTeacherParts(); // teacher schedule ইত্যাদি

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function renderTeachers() {
  const admin = isAdmin();

  let columns = ["NAME", "SUBJECT"];
  if (admin) {
    columns = ["NAME", "SUBJECT", "DESIGNATION", "TEACHER ID", "ACTIONS"];
  }
  setHead("teacherHead", columns);

  const body = $("teacherTable");
  body.innerHTML = "";

  if (teachers.length === 0) {
    body.append(emptyRow(columns.length, "No teachers added yet."));
    return;
  }

  for (let i = 0; i < teachers.length; i++) {
    body.append(teacherRow(teachers[i], admin));
  }
}

// table-এর এক লাইন
function teacherRow(t, admin) {
  if (!admin) {
    return textRow([t.name, t.subject || "—"]);
  }

  const tr = textRow([t.name, t.subject || "—", t.designation || "—", t.username]);

  const td = document.createElement("td");
  td.append(
    actionButton("Profile", function () { openTeacherProfile(t.username); }),
    actionButton("Edit", function () { editTeacher(t); }),
    actionButton("Reset password", function () { resetPassword(t.username, t.name); }),
    actionButton("Remove", function () { removeTeacher(t.username, t.name); }, true)
  );
  tr.append(td);

  return tr;
}

// নতুন teacher যোগ
$("teacherForm").addEventListener("submit", async function (event) {
  event.preventDefault();

  // edit করার সময় আলাদা function (teacher_form.js)
  if (isEditingTeacher()) {
    saveTeacherEdit();
    return;
  }

  const teacher = {
    name: $("tName").value.trim(),
    subject: $("tSubject").value.trim(),
    username: $("tUser").value.trim(), // Teacher ID, যেমন t021
    password: $("tPass").value
  };
  addTeacherDetails(teacher); // phone, designation ইত্যাদি (teacher_form.js)

  try {
    await api(API + "/teachers", jsonRequest("POST", teacher));

    $("teacherForm").reset();
    showMessage("dashMessage", "Teacher added. They log in with their name.");
    await loadTeachers();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

async function removeTeacher(username, name) {
  if (!confirm("Remove teacher " + name + "? They will lose access immediately.")) {
    return;
  }

  try {
    await api(API + "/teacher?username=" + encodeURIComponent(username), { method: "DELETE" });
    showMessage("dashMessage", "Teacher removed.");
    await loadTeachers();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// password আবার আগের নিয়মে: student = Reg No, teacher = Teacher ID
async function resetPassword(username, name) {
  if (!confirm("Reset the password of " + name + "?")) {
    return;
  }

  try {
    const result = await api(API + "/reset-password?username=" + encodeURIComponent(username), { method: "POST" });
    showCreds("New password for " + name, result.username, result.password);

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}
