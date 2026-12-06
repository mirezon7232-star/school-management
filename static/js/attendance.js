

let attendanceList = [];

function todayDate() {
  const d = new Date();

  let month = d.getMonth() + 1;
  let day = d.getDate();

  if (month < 10) {
    month = "0" + month;
  }
  if (day < 10) {
    day = "0" + day;
  }

  return d.getFullYear() + "-" + month + "-" + day;
}


async function fillClassDropdown(selectId, firstText) {
  const select = $(selectId);
  const oldValue = select.value;
  const classList = await api(API + "/classes");

  select.innerHTML = "";

  if (firstText !== "") {
    select.add(new Option(firstText, ""));
  }

  for (let i = 0; i < classList.length; i++) {
    select.add(new Option(classList[i].name, classList[i].name));
  }


  for (let i = 0; i < select.options.length; i++) {
    if (select.options[i].value === oldValue) {
      select.value = oldValue;
    }
  }
}

async function fillMySections() {
  const select = $("attGroup");
  const oldValue = select.value;
  const list = await api(API + "/my-sections");

  select.innerHTML = "";
  for (let i = 0; i < list.length; i++) {
    const s = list[i];
    select.add(new Option(classNumberLabel(s.class) + " - Section " + s.name, s.class + "|" + s.name));
  }
  if (oldValue) select.value = oldValue;
  if (select.value === "" && select.options.length > 0) select.value = select.options[0].value;

  return list.length;
}

async function loadAttendance() {
  if (!isAdmin()) {
    return;
  }

  const count = await fillMySections();

  if (count === 0) {
    attendanceList = [];
    $("attHint").textContent = "You are not a class teacher, so you cannot take student attendance.";
    $("attTable").innerHTML = "";
    $("attHead").innerHTML = "";
    $("attCount").textContent = "";
    $("attSave").style.display = "none";
    $("attAllPresent").style.display = "none";
    return;
  }
  $("attSave").style.display = "";
  $("attAllPresent").style.display = "";

  const parts = $("attGroup").value.split("|"); // "Class Eight|A"

  
  if ($("attDate").value === "") {
    $("attDate").value = todayDate();
    $("attDate").max = todayDate();
  }

  try {
    const url = API + "/attendance?date=" + encodeURIComponent($("attDate").value) +
      "&class=" + encodeURIComponent(parts[0]) +
      "&section=" + encodeURIComponent(parts[1]);

    const data = await api(url);


    attendanceList = data.records;
    attendanceList.sort(function (a, b) {
      return a.roll - b.roll;
    });

    if (data.holiday) {
      $("attHint").textContent = "This day is a holiday: " + data.holiday + ". You can still save if school was open.";
    } else if (data.weekend) {
      $("attHint").textContent = "This day is Friday or Saturday (weekly holiday). You can still save if school was open.";
    } else {
      $("attHint").textContent = "Tap P (present), L (late) or A (absent) for each student, then press Save.";
    }

    showAttendanceTable();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function showAttendanceTable() {
  setHead("attHead", ["ROLL", "NAME", "STATUS"]);

  const body = $("attTable");
  body.innerHTML = "";

  if (attendanceList.length === 0) {
    body.append(emptyRow(3, "No students in this section yet."));
    updateAttendanceCount();
    return;
  }

  for (let i = 0; i < attendanceList.length; i++) {
    const record = attendanceList[i];
    const tr = textRow([record.roll, record.name]);

   
    const td = document.createElement("td");
    const choices = [["present", "P"], ["late", "L"], ["absent", "A"]];

    for (let j = 0; j < choices.length; j++) {
      const status = choices[j][0];
      const b = document.createElement("button");
      b.type = "button";
      b.textContent = choices[j][1];
      b.title = status;
      b.className = "att-btn " + status;
      if (record.status === status) {
        b.className = "att-btn " + status + " on"; // বাছাই করা button রঙিন
      }

      b.onclick = function () {
     
        if (record.status === status) {
          record.status = "";
        } else {
          record.status = status;
        }
        showAttendanceTable();
      };

      td.append(b);
    }

    tr.append(td);
    body.append(tr);
  }

  updateAttendanceCount();
}


function updateAttendanceCount() {
  $("attCount").textContent = countText(attendanceList);
}

function countText(list) {
  if (list.length === 0) {
    return "";
  }

  let present = 0;
  let late = 0;
  let absent = 0;
  let notMarked = 0;

  for (let i = 0; i < list.length; i++) {
    const status = list[i].status;

    if (status === "present") {
      present++;
    } else if (status === "late") {
      late++;
    } else if (status === "absent") {
      absent++;
    } else {
      notMarked++;
    }
  }

  const percent = Math.round((present + late) * 100 / list.length);

  return "Present " + present + " · Late " + late + " · Absent " + absent +
    " · Not marked " + notMarked + " · " + percent + "% in school";
}

$("attDate").addEventListener("change", loadAttendance);
$("attGroup").addEventListener("change", loadAttendance);

$("attAllPresent").addEventListener("click", function () {
  for (let i = 0; i < attendanceList.length; i++) {
    attendanceList[i].status = "present";
  }
  showAttendanceTable();
});

$("attSave").addEventListener("click", async function () {
  if (attendanceList.length === 0) {
    return;
  }

  const records = [];
  for (let i = 0; i < attendanceList.length; i++) {
    records.push({
      studentId: attendanceList[i].studentId,
      status: attendanceList[i].status
    });
  }

  try {
    const result = await api(API + "/attendance", jsonRequest("POST", {
      date: $("attDate").value,
      records: records
    }));

    showMessage("dashMessage", "Attendance saved: " + result.present + " present, " +
      result.late + " late, " + result.absent + " absent.");

    loadDashboard();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});
