// student_list.js - student-দের list, student যোগ / edit / delete, আমার তথ্য

async function loadStudents() {
  try {
    students = await api(API + "/students");

    renderStudents();
    renderMyInfo();
    loadDashboardParts(); // student বদলালে বাকি অংশও update হবে

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// search box-এ লেখা এই student-এর কোনো তথ্যে আছে কিনা
function studentMatchesSearch(s, search) {
  let text = s.name + " " + s.roll;
  if (isAdmin()) {
    text = text + " " + s.id + " " + s.regNo + " " + s.class + " " + s.username;
  }
  return text.toLowerCase().includes(search);
}

function renderStudents() {
  const admin = isAdmin();
  const search = $("searchInput").value.trim().toLowerCase();

  let columns = ["NAME", "ROLL"];
  if (admin) {
    columns = ["ID", "NAME", "REG NO", "ROLL", "CLASS", "USERNAME", "ACTIONS"];
  }
  setHead("studentHead", columns);

  // class বাছাই আর search মিলিয়ে list বানাই
  const list = [];
  for (let i = 0; i < students.length; i++) {
    const s = students[i];
    if (matchesClassFilter(s) && studentMatchesSearch(s, search)) {
      list.push(s);
    }
  }

  $("studentCountText").textContent = "Showing " + list.length + " of " + students.length;

  const body = $("studentTable");
  body.innerHTML = "";

  if (list.length === 0) {
    body.append(emptyRow(columns.length, "No students found."));
    return;
  }

  for (let i = 0; i < list.length; i++) {
    body.append(studentRow(list[i], admin));
  }
}

// table-এর এক লাইন
function studentRow(s, admin) {
  if (!admin) {
    let name = s.name;
    if (s.own) {
      name = name + " (you)";
    }
    return textRow([name, s.roll]);
  }

  const tr = textRow([s.id, s.name, s.regNo || "—", s.roll, classWithSection(s), s.username]);

  const td = document.createElement("td");
  td.append(
    actionButton("Profile", function () { openProfile(s.id); }),
    actionButton("Edit", function () { editStudent(s); }),
    actionButton("Reset password", function () { resetPassword(s.username, s.name); }),
    actionButton("Delete", function () { deleteStudent(s); }, true)
  );
  tr.append(td);

  return tr;
}

// student নিজে login করলে "My Information" page
function renderMyInfo() {
  const box = $("myInfo");
  box.innerHTML = "";

  if (isAdmin()) {
    return;
  }

  let me = null;
  for (let i = 0; i < students.length; i++) {
    if (students[i].own) {
      me = students[i];
    }
  }

  if (me === null) {
    box.textContent = "No student record is linked to this account.";
    return;
  }

  const rows = [
    ["Name", me.name],
    ["Reg No", me.regNo],
    ["Roll", me.roll],
    ["Class", me.class],
    ["Section", me.section],
    ["Guardian", me.guardian],
    ["Login username", me.username]
  ];

  for (let i = 0; i < rows.length; i++) {
    const row = document.createElement("div");
    const label = document.createElement("strong");

    row.className = "check";
    label.textContent = rows[i][0] + ": ";

    row.append(label, String(rows[i][1] || "—"));
    box.append(row);
  }
}

$("searchInput").addEventListener("input", renderStudents);

// ---------- Add / Edit student form ----------

// form-এর class আর section dropdown
fillClassSelect("className", "Choose class");
fillSectionSelect("section", "Choose section");

$("studentForm").addEventListener("submit", async function (event) {
  event.preventDefault();

  const id = $("studentId").value; // খালি = নতুন student, নইলে edit

  const student = {
    name: $("name").value.trim(),
    regNo: $("regNo").value.trim(),
    roll: Number($("roll").value),
    class: $("className").value,
    guardian: $("guardian").value.trim()
  };

  addExtraFields(student); // section, gender, guardian info ইত্যাদি (students.js)

  try {
    if (id === "") {
      const saved = await api(API + "/students", jsonRequest("POST", student));
      showCreds("Student added: " + saved.name, saved.username, saved.password);
      showMessage("dashMessage", "Student added.");
    } else {
      await api(API + "/student?id=" + id, jsonRequest("PUT", student));
      showMessage("dashMessage", "Student updated.");
    }

    resetStudentForm();
    await loadStudents();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

// list-এর Edit button চাপলে form ভরে দেওয়া
function editStudent(s) {
  $("studentId").value = s.id;
  $("name").value = s.name;
  $("regNo").value = s.regNo || "";
  $("roll").value = s.roll;
  $("className").value = fixClassName(s.class);
  $("guardian").value = s.guardian || "";
  fillExtraFields(s); // students.js

  $("formTitle").textContent = "Edit student #" + s.id;
  $("saveButton").textContent = "Update student";

  openPage("student-add"); // edit form আলাদা page-এ
}

async function deleteStudent(s) {
  if (!confirm("Delete student " + s.name + "? Their login will be removed too.")) {
    return;
  }

  try {
    await api(API + "/student?id=" + s.id, { method: "DELETE" });
    showMessage("dashMessage", "Student deleted.");
    await loadStudents();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function resetStudentForm() {
  $("studentForm").reset();
  $("studentId").value = "";

  $("formTitle").textContent = "＋ Add a student";
  $("saveButton").textContent = "Save student";
}
