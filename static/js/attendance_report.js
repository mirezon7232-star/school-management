

let lastReport = null; 
let lastReportTitle = "";


const STATUS_LETTER = {
  present: "P",
  late: "L",
  absent: "A"
};

const STATUS_NAME = {
  present: "Present",
  late: "Late",
  absent: "Absent"
};


function setupAttendanceReport() {
  if (isAdmin()) {
    if ($("rpDate").value === "") {
      $("rpDate").value = todayDate();
      $("rpDate").max = todayDate();
    }
    if ($("rpMonth").value === "") {
      $("rpMonth").value = thisMonthText();
    }
    fillReportClasses();
  } else {
    if ($("myAttMonth").value === "") {
      $("myAttMonth").value = thisMonthText();
    }
    loadMyAttendance();
  }
}

function fillReportClasses() {
  const select = $("rpClass");
  const oldValue = select.value;

  const seen = [];
  for (let i = 0; i < students.length; i++) {
    const value = students[i].class + "|" + (students[i].section || "");
    if (!seen.includes(value)) {
      seen.push(value);
    }
  }
  seen.sort();

  select.innerHTML = "";
  select.add(new Option("All classes", ""));

  for (let i = 0; i < seen.length; i++) {
    const parts = seen[i].split("|");
    select.add(new Option(classLabel(parts[0], parts[1]), seen[i]));
  }

  select.value = oldValue;
  if (select.value !== oldValue) {
    select.value = "";
  }
}


function showReportControls() {
  const isDaily = $("rpType").value === "daily";

  if (isDaily) {
    $("rpDateBox").style.display = "";
    $("rpMonthBox").style.display = "none";
  } else {
    $("rpDateBox").style.display = "none";
    $("rpMonthBox").style.display = "";
  }
}

async function showReport() {
  const type = $("rpType").value;

  let classPart = "";
  let classText = "All classes";
  if ($("rpClass").value !== "") {
    const parts = $("rpClass").value.split("|");
    classPart = "&class=" + encodeURIComponent(parts[0]) + "&section=" + encodeURIComponent(parts[1]);
    classText = classLabel(parts[0], parts[1]);
  }

  try {
    if (type === "daily") {
      const data = await api(API + "/attendance/daily?date=" +
        encodeURIComponent($("rpDate").value) + classPart);

      data.type = "daily";
      lastReport = data;
      lastReportTitle = "Daily attendance: " + new Date(data.date).toDateString() + " (" + classText + ")";
      drawDailyReport(data, $("reportOutput"));

    } else {
      const data = await api(API + "/attendance/monthly?month=" +
        encodeURIComponent($("rpMonth").value) + classPart);

      data.type = "monthly";
      lastReport = data;
      lastReportTitle = "Monthly attendance: " + monthName(data.month) + " (" + classText + ")";
      drawMonthlyReport(data, $("reportOutput"));
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}


function drawChips(box, items) {
  const row = makeElement("div", "report-chips");

  for (let i = 0; i < items.length; i++) {
    const chip = makeElement("div", "report-chip " + (items[i][2] || ""));
    chip.append(makeElement("strong", "", items[i][1]));
    chip.append(makeElement("span", "", items[i][0]));
    row.append(chip);
  }

  box.append(row);
}

function statusBadge(status) {
  if (!status) {
    return makeElement("span", "status-badge s-none", "Not marked");
  }
  return makeElement("span", "status-badge s-" + status, STATUS_NAME[status]);
}

function makeTable(head) {
  const wrap = makeElement("div", "table-wrap");
  const table = document.createElement("table");
  const thead = document.createElement("thead");
  const tr = document.createElement("tr");

  for (let i = 0; i < head.length; i++) {
    tr.append(makeElement("th", "", head[i]));
  }

  thead.append(tr);
  table.append(thead);
  table.append(document.createElement("tbody"));
  wrap.append(table);

  return wrap;
}


function drawDailyReport(data, box) {
  box.innerHTML = "";
  box.append(makeElement("h4", "form-subtitle", lastReportTitle));

  if (data.weekend) {
    box.append(makeElement("p", "hint", "This day is a weekly holiday (Friday or Saturday)."));
  }

  const t = data.total;
  const chips = [
    ["Total", t.total, ""],
    ["Present", t.present, "c-present"],
    ["Late", t.late, "c-late"],
    ["Absent", t.absent, "c-absent"]
  ];
  chips.push(["Not marked", t.notMarked, ""]);
  chips.push(["Attendance", t.percent + "%", "c-percent"]);
  drawChips(box, chips);

  if (data.byClass.length > 1) {
    box.append(makeElement("h4", "form-subtitle", "Class by class"));

    const wrap = makeTable(["CLASS", "TOTAL", "PRESENT", "LATE", "ABSENT", "NOT MARKED", "ATTENDANCE"]);
    const tbody = wrap.querySelector("tbody");

    for (let i = 0; i < data.byClass.length; i++) {
      const c = data.byClass[i];
      tbody.append(textRow([classLabel(c.class, c.section), c.total, c.present, c.late, c.absent, c.notMarked, c.percent + "%"]));
    }
    box.append(wrap);
  }

  box.append(makeElement("h4", "form-subtitle", "Everyone"));

  const head = ["ROLL", "NAME", "CLASS", "STATUS", "GUARDIAN PHONE"];

  const wrap = makeTable(head);
  const tbody = wrap.querySelector("tbody");

  if (data.rows.length === 0) {
    tbody.append(emptyRow(head.length, "Nobody to show."));
  }

  for (let i = 0; i < data.rows.length; i++) {
    const r = data.rows[i];
    const tr = textRow([r.roll, r.name, classLabel(r.class, r.section)]);

    const statusCell = document.createElement("td");
    statusCell.append(statusBadge(r.status));
    tr.append(statusCell);

    let phone = "";
    if (r.status === "absent" || r.status === "late") {
      phone = r.guardianPhone || "-";
    }
    tr.append(makeElement("td", "", phone));

    if (r.status === "absent") {
      tr.className = "row-absent";
    }

    tbody.append(tr);
  }

  box.append(wrap);
}


function drawMonthlyReport(data, box, isMine) {
  box.innerHTML = "";

  if (!isMine) {
    box.append(makeElement("h4", "form-subtitle", lastReportTitle));
  }

  let totalPercent = 0;
  let counted = 0;
  let lowCount = 0;

  for (let i = 0; i < data.rows.length; i++) {
    const r = data.rows[i];
    if (r.present + r.late + r.absent > 0) {
      totalPercent = totalPercent + r.percent;
      counted++;
      if (r.percent < 75) {
        lowCount++;
      }
    }
  }

  let average = 0;
  if (counted > 0) {
    average = Math.round(totalPercent / counted);
  }

  if (isMine) {
    if (data.rows.length === 0) {
      box.append(makeElement("p", "muted", "No student record is linked to this account."));
      return;
    }

    const me = data.rows[0];

    let percentColor = "c-percent";
    if (me.percent < 75 && counted > 0) {
      percentColor = "c-absent"; // ৭৫%-এর নিচে লাল
    }

    drawChips(box, [
      ["Days present", me.present, "c-present"],
      ["Days late", me.late, "c-late"],
      ["Days absent", me.absent, "c-absent"],
      ["Attendance", me.percent + "%", percentColor]
    ]);

    if (me.percent < 75 && counted > 0) {
      box.append(makeElement("p", "hint low-warning", "Your attendance is below 75% this month. Try to come every day."));
    }
  } else {
    let lowColor = "";
    if (lowCount > 0) {
      lowColor = "c-absent";
    }

    drawChips(box, [
      ["Days attendance taken", data.workingDays, ""],
      ["People", data.rows.length, ""],
      ["Average attendance", average + "%", "c-percent"],
      ["Below 75%", lowCount, lowColor]
    ]);
  }


  const head = ["NAME"];
  for (let d = 1; d <= data.daysInMonth; d++) {
    head.push(String(d));
  }
  head.push("P", "L", "A", "%");

  const wrap = makeTable(head);
  wrap.querySelector("table").className = "register";
  const tbody = wrap.querySelector("tbody");


  const headCells = wrap.querySelectorAll("th");
  for (let d = 1; d <= data.daysInMonth; d++) {
    if (isWeekendDay(data.month, d)) {
      headCells[d].className = "weekend";
    }
  }

  if (data.rows.length === 0) {
    tbody.append(emptyRow(head.length, "Nobody to show."));
  }

  for (let i = 0; i < data.rows.length; i++) {
    const r = data.rows[i];
    const tr = document.createElement("tr");

    let name = r.name;
    if (r.roll) {
      name = r.roll + ". " + r.name;
    }
    tr.append(makeElement("th", "register-name", name));

    for (let d = 1; d <= data.daysInMonth; d++) {
      let day = String(d);
      if (d < 10) {
        day = "0" + d;
      }

      const marks = r.marks || {}; 
      const status = marks[day];
      let letter = "";
      if (status) {
        letter = STATUS_LETTER[status];
      }
      const cell = makeElement("td", "", letter);

      if (status) {
        cell.className = "m-" + status;
        cell.title = day + ": " + STATUS_NAME[status];
      } else if (isWeekendDay(data.month, d)) {
        cell.className = "weekend";
      }

      tr.append(cell);
    }

    tr.append(makeElement("td", "", r.present));
    tr.append(makeElement("td", "", r.late));
    tr.append(makeElement("td", "", r.absent));
    tr.append(makeElement("td", "register-percent", r.percent + "%"));

    
    if (r.percent < 75 && r.present + r.late + r.absent > 0) {
      tr.className = "row-low";
    }

    tbody.append(tr);
  }

  box.append(wrap);
  box.append(makeElement("p", "hint",
    "P = Present, L = Late, A = Absent. Rows in red are below 75%. Grey columns are Fridays and Saturdays."));
}


function isWeekendDay(month, d) {
  const parts = month.split("-");
  const date = new Date(Number(parts[0]), Number(parts[1]) - 1, d);
  return date.getDay() === 5 || date.getDay() === 6;
}



async function loadMyAttendance() {
  try {
    const data = await api(API + "/attendance/monthly?month=" + encodeURIComponent($("myAttMonth").value));
    drawMonthlyReport(data, $("myAttendanceOutput"), true);
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// ---------- Print ----------

function printReport() {
  if (!lastReport) {
    alert("Press 'Show report' first.");
    return;
  }

  const page = makeElement("div", "report-print");
  page.append(makeElement("h2", "", SCHOOL_NAME));
  
  const copy = $("reportOutput").cloneNode(true);
  copy.removeAttribute("id");
  page.append(copy);
  page.append(makeElement("p", "routine-date", "Printed on " + todayDate()));

  printElement(page);
}


function csvCell(value) {
  let text = String(value);


  if (text.length > 0 && "=+-@".includes(text[0])) {
    text = "'" + text;
  }

  return '"' + text.split('"').join('""') + '"';
}

function downloadCsv() {
  if (!lastReport) {
    alert("Press 'Show report' first.");
    return;
  }

  const data = lastReport;
  const lines = [];

  if (data.type === "daily") {
    lines.push(["Roll", "Name", "Class", "Section", "Status", "Guardian phone"]);
    for (let i = 0; i < data.rows.length; i++) {
      const r = data.rows[i];
      lines.push([r.roll, r.name, r.class, r.section || "", STATUS_NAME[r.status] || "Not marked", r.guardianPhone || ""]);
    }
  } else {
    const head = ["Name", "Roll", "Class", "Section"];
    for (let d = 1; d <= data.daysInMonth; d++) {
      head.push(String(d));
    }
    head.push("Present", "Late", "Absent", "Percent");
    lines.push(head);

    for (let i = 0; i < data.rows.length; i++) {
      const r = data.rows[i];
      const line = [r.name, r.roll || "", r.class || "", r.section || ""];
      const marks = r.marks || {};

      for (let d = 1; d <= data.daysInMonth; d++) {
        let day = String(d);
        if (d < 10) {
          day = "0" + d;
        }
        line.push(STATUS_LETTER[marks[day]] || "");
      }

      line.push(r.present, r.late, r.absent, r.percent + "%");
      lines.push(line);
    }
  }


  let csv = "";
  for (let i = 0; i < lines.length; i++) {
    const cells = [];
    for (let j = 0; j < lines[i].length; j++) {
      cells.push(csvCell(lines[i][j]));
    }
    csv = csv + cells.join(",") + "\r\n";
  }

  const blob = new Blob(["\uFEFF" + csv], { type: "text/csv;charset=utf-8" });

  let fileName = "attendance-" + data.month + ".csv";
  if (data.type === "daily") {
    fileName = "attendance-" + data.date + ".csv";
  }

  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = fileName;
  link.click();
  URL.revokeObjectURL(link.href);
}


$("rpType").addEventListener("change", showReportControls);
$("rpShow").addEventListener("click", showReport);
$("rpPrint").addEventListener("click", printReport);
$("rpCsv").addEventListener("click", downloadCsv);
$("myAttMonth").addEventListener("change", loadMyAttendance);
