// subjects.js - কোন class-এ কোন subject

async function loadSubjects() {
  if (!isAdmin()) {
    return;
  }

  try {
    await fillClassDropdown("sbClass", ""); // এই function attendance.js-এ আছে
    await fillSubjectGroups();
    showSubjects();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function showSubjects() {
  const className = $("sbClass").value;

  setHead("subjectHead", ["CODE", "SUBJECT", "FULL MARKS", "TYPE", "GROUP", "ACTION"]); // GROUP
  const body = $("subjectTable");
  body.innerHTML = "";

  if (className === "") {
    return;
  }

  try {
    const list = await api(API + "/subjects?class=" + encodeURIComponent(className));

    if (list.length === 0) {
      body.append(emptyRow(6, "No subjects in " + className + " yet."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      const s = list[i];

      let type = "Main";
      if (s.optional) {
        type = "Optional (4th)";
      }

      const tr = textRow([s.code || "-", s.name, s.fullMarks, type, s.group || "All"]);
      const td = document.createElement("td");
      td.append(actionButton("Remove", function () { removeSubject(s); }, true));
      tr.append(td);
      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function removeSubject(s) {
  if (!confirm("Remove " + s.name + " from " + s.class + "? Its marks in every exam will be deleted.")) {
    return;
  }

  try {
    await api(API + "/subjects?id=" + s.id, { method: "DELETE" });
    showMessage("dashMessage", s.name + " removed.");
    showSubjects();
    fillMarksSubjects();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("subjectForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/subjects", jsonRequest("POST", {
      class: $("sbClass").value,
      name: $("sbName").value.trim(),
      code: $("sbCode").value.trim(),
      fullMarks: Number($("sbFull").value),
      optional: $("sbOptional").checked,
      group: $("sbGroup").value
    }));

    showMessage("dashMessage", "Subject added.");
    $("sbName").value = "";
    $("sbCode").value = "";
    $("sbOptional").checked = false;
    $("sbName").focus();

    showSubjects();
    fillMarksSubjects();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

// class-এর group গুলো দিয়ে subject form-এর group dropdown
async function fillSubjectGroups() {
  const className = $("sbClass").value;
  const select = $("sbGroup");
  select.innerHTML = "";
  select.add(new Option("All groups", ""));

  if (className === "") {
    return;
  }

  const list = await api(API + "/groups?class=" + encodeURIComponent(className));
  for (let i = 0; i < list.length; i++) {
    select.add(new Option(list[i].name + " only", list[i].name));
  }
}

$("sbClass").addEventListener("change", function () {
  fillSubjectGroups();
  showSubjects();
});
