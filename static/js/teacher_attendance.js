// teacher_attendance.js - teacher-দের হাজিরা
// main admin: হাজিরা নেয় (P / L / A button)
// teacher: শুধু নিজের সব দিনের হাজিরা দেখে

let teacherAttendanceList = [];

// ---------- main admin: হাজিরা নেওয়া ----------

async function loadTeacherAttendance() {
  if (!isAdmin() || !currentUser.owner) {
    return;
  }

  // প্রথমবার আজকের তারিখ
  if ($("taDate").value === "") {
    $("taDate").value = todayDate();
    $("taDate").max = todayDate();
  }

  try {
    const data = await api(API + "/teacher-attendance?date=" + $("taDate").value);
    teacherAttendanceList = data.records;

    if (data.weekend) {
      $("taHint").textContent = "This day is Friday or Saturday (weekly holiday).";
    } else {
      $("taHint").textContent = "Tap P (present), L (late) or A (absent) for each teacher, then press Save.";
    }

    showTeacherAttendanceTable();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function showTeacherAttendanceTable() {
  setHead("taHead", ["NAME", "SUBJECT", "STATUS"]);

  const body = $("taTable");
  body.innerHTML = "";

  for (let i = 0; i < teacherAttendanceList.length; i++) {
    const record = teacherAttendanceList[i];
    const tr = textRow([record.name, record.subject]);

    // P, L, A - ৩টা button (attendance.js-এর মতো)
    const td = document.createElement("td");
    const choices = [["present", "P"], ["late", "L"], ["absent", "A"]];

    for (let j = 0; j < choices.length; j++) {
      const status = choices[j][0];
      const button = document.createElement("button");
      button.type = "button";
      button.textContent = choices[j][1];
      button.className = "att-btn " + status;
      if (record.status === status) {
        button.className = "att-btn " + status + " on";
      }

      button.onclick = function () {
        // আবার চাপলে বাতিল
        if (record.status === status) {
          record.status = "";
        } else {
          record.status = status;
        }
        showTeacherAttendanceTable();
      };

      td.append(button);
    }

    tr.append(td);
    body.append(tr);
  }

  $("taCount").textContent = countText(teacherAttendanceList); // attendance.js
}

$("taDate").addEventListener("change", loadTeacherAttendance);

$("taAllPresent").addEventListener("click", function () {
  for (let i = 0; i < teacherAttendanceList.length; i++) {
    teacherAttendanceList[i].status = "present";
  }
  showTeacherAttendanceTable();
});

$("taSave").addEventListener("click", async function () {
  const records = [];
  for (let i = 0; i < teacherAttendanceList.length; i++) {
    records.push({
      username: teacherAttendanceList[i].username,
      status: teacherAttendanceList[i].status
    });
  }

  try {
    await api(API + "/teacher-attendance", jsonRequest("POST", {
      date: $("taDate").value,
      records: records
    }));
    showMessage("dashMessage", "Teacher attendance saved.");

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

// ---------- teacher: নিজের হাজিরা ----------

async function loadMyTeacherAttendance() {
  if (!isAdmin() || currentUser.owner) {
    return; // শুধু teacher
  }

  try {
    const data = await api(API + "/my-teacher-attendance");

    $("mtPresent").textContent = data.present;
    $("mtLate").textContent = data.late;
    $("mtAbsent").textContent = data.absent;
    $("mtPercent").textContent = data.percent + "%";

    setHead("mtHead", ["DATE", "DAY", "STATUS"]);

    const body = $("mtTable");
    body.innerHTML = "";

    if (data.days.length === 0) {
      body.append(emptyRow(3, "No attendance taken yet."));
      return;
    }

    for (let i = 0; i < data.days.length; i++) {
      const d = data.days[i];
      const tr = textRow([d.date, d.day, ""]);

      // রঙিন লেখা: Present সবুজ, Late হলুদ, Absent লাল
      const tag = document.createElement("span");
      tag.className = "att-tag " + d.status;
      tag.textContent = d.status.charAt(0).toUpperCase() + d.status.slice(1);
      tr.children[2].append(tag);

      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}
