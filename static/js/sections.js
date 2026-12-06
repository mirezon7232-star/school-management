// sections.js - Section management

async function loadSections() {
  if (!isAdmin()) {
    return;
  }

  try {
    await fillClassDropdown("secClass", ""); // attendance.js-এ আছে
    fillTeacherSelect("secTeacher", "No class teacher"); // teacher_schedule.js-এ আছে
    showSections();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function showSections() {
  const className = $("secClass").value;

  setHead("secHead", ["SECTION", "STUDENTS / SEATS", "ROOM", "CLASS TEACHER", "ACTION"]);
  const body = $("secTable");
  body.innerHTML = "";

  if (className === "") {
    return;
  }

  try {
    const list = await api(API + "/sections?class=" + encodeURIComponent(className));

    if (list.length === 0) {
      body.append(emptyRow(5, className + " has no sections yet."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      const sec = list[i];

      let seats = sec.students + " / no limit";
      if (sec.capacity > 0) {
        seats = sec.students + " / " + sec.capacity;
      }

      const tr = textRow([sec.name, seats, sec.room || "-", sec.teacherName || "-"]);

      // ভরে গেলে লাল
      if (sec.capacity > 0 && sec.students >= sec.capacity) {
        tr.children[1].className = "full-text";
        tr.children[1].textContent = seats + " (full)";
      }

      const td = document.createElement("td");
      if (sec.students === 0) {
        td.append(actionButton("Remove", function () { removeSection(sec); }, true));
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

async function removeSection(sec) {
  if (!confirm("Remove section " + sec.name + " of " + sec.class + "?")) {
    return;
  }

  try {
    await api(API + "/sections?id=" + sec.id, { method: "DELETE" });
    showSections();
    fillStudentTools();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("sectionForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/sections", jsonRequest("POST", {
      class: $("secClass").value,
      name: $("secName").value.trim(),
      capacity: Number($("secCapacity").value),
      room: $("secRoom").value.trim(),
      classTeacher: $("secTeacher").value
    }));

    showMessage("dashMessage", "Section added.");
    $("secName").value = "";
    $("secRoom").value = "";
    showSections();
    fillStudentTools(); // student form-এর section suggestion

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("secClass").addEventListener("change", showSections);
