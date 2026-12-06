// results.js - Merit list আর Report card

let lastMerit = null;
let lastReportCard = null;

function fillResultSelects() {
  fillSimpleSelect("rsClass", "", studentClasses()); // marks.js-এ আছে
  fillSimpleSelect("rsSection", "All sections", sectionsOf($("rsClass").value));
}

// GPA সবসময় দুই দশমিক ঘরে: 4.2 -> "4.20"
function gpaText(gpa) {
  return Number(gpa).toFixed(2);
}

// ---------- Merit list ----------

async function showMeritList() {
  const examId = $("rsExam").value;
  const className = $("rsClass").value;

  if (examId === "" || className === "") {
    showMessage("dashMessage", "Choose an exam and a class.", "error");
    return;
  }

  try {
    const data = await api(API + "/results?exam=" + examId +
      "&class=" + encodeURIComponent(className) +
      "&section=" + encodeURIComponent($("rsSection").value));

    data.className = className;
    data.section = $("rsSection").value;
    lastMerit = data;

    drawMeritList(data, $("meritOutput"));

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function meritTitle(data) {
  return "Merit list: " + data.exam.name + " " + data.exam.year + ", " + classLabel(data.className, data.section);
}

function drawMeritList(data, box) {
  box.innerHTML = "";
  box.append(makeElement("h4", "form-subtitle", meritTitle(data)));

  if (data.subjectCount === 0) {
    box.append(makeElement("p", "hint", "This class has no subjects yet. Add subjects first."));
    return;
  }

  const sum = data.summary;
  const chips = [
    ["Students", sum.total, ""],
    ["Passed", sum.passed, "c-present"],
    ["Failed", sum.failed, "c-absent"],
    ["Pass rate", sum.passRate + "%", "c-percent"],
    ["GPA 5.00", sum.aPlus, "c-late"]
  ];
  if (sum.incomplete > 0) {
    chips.push(["Marks missing", sum.incomplete, ""]);
  }
  drawChips(box, chips); // attendance_report.js-এ আছে

  const wrap = makeTable(["POSITION", "ROLL", "NAME", "SECTION", "TOTAL", "GPA", "GRADE", "RESULT", ""]);
  const tbody = wrap.querySelector("tbody");

  // print-এর সময় শেষ কলাম (button) বাদ যাবে
  const headCells = wrap.querySelectorAll("th");
  headCells[headCells.length - 1].className = "no-print";

  for (let i = 0; i < data.results.length; i++) {
    const r = data.results[i];

    let position = String(r.position);
    if (r.status !== "Passed") {
      position = "-"; // fail বা incomplete হলে position দেই না
    }

    const tr = textRow([position, r.roll, r.name, r.section || "-", r.total + " / " + r.fullTotal, gpaText(r.gpa), r.grade]);

    // Result
    let resultText = r.status;
    if (r.status === "Failed") {
      resultText = "Failed in " + r.failedSubjects;
    } else if (r.status === "Incomplete") {
      resultText = r.missing + " marks missing";
    }
    const resultCell = document.createElement("td");
    resultCell.append(makeElement("span", "result-tag r-" + r.status.toLowerCase(), resultText));
    tr.append(resultCell);

    // Report card button
    const actionCell = makeElement("td", "no-print");
    actionCell.append(actionButton("Report card", function () { openReportCard(data.exam.id, r.studentId); }));
    tr.append(actionCell);

    // প্রথম তিনজন আলাদা রঙে
    if (r.status === "Passed" && r.position <= 3) {
      tr.className = "top-" + r.position;
    }
    if (r.status === "Failed") {
      tr.className = "row-absent";
    }

    tbody.append(tr);
  }

  box.append(wrap);
}

function printMeritList() {
  if (!lastMerit) {
    alert("Press 'Show merit list' first.");
    return;
  }

  const page = makeElement("div", "report-print");
  page.append(makeElement("h2", "", SCHOOL_NAME));

  const copy = $("meritOutput").cloneNode(true);
  copy.removeAttribute("id");

  // button-এর কলাম বাদ দেই
  const buttons = copy.querySelectorAll(".no-print");
  for (let i = 0; i < buttons.length; i++) {
    buttons[i].remove();
  }

  page.append(copy);
  page.append(makeElement("p", "routine-date", "Printed on " + todayDate()));
  printElement(page);
}

// ---------- Report card ----------

async function openReportCard(examId, studentId) {
  try {
    const data = await api(API + "/report-card?exam=" + examId + "&student=" + studentId);
    lastReportCard = data;

    $("reportCardTitle").textContent = "Report card: " + data.result.name;
    const box = $("reportCardBox");
    box.innerHTML = "";
    box.append(buildReportCard(data));

    $("reportCardModal").style.display = "flex";
    $("reportCardClose").focus();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function closeReportCard() {
  $("reportCardModal").style.display = "none";
}

// report card-এর পুরো কাগজ বানানো
function buildReportCard(data) {
  const r = data.result;
  const card = makeElement("div", "report-card");

  // মাথা
  const top = makeElement("div", "rc-top");
  top.append(makeElement("h2", "", SCHOOL_NAME));
  top.append(makeElement("div", "rc-sub", "Academic Report Card"));
  top.append(makeElement("div", "rc-exam", data.exam.name + " Examination " + data.exam.year));
  card.append(top);

  // student-এর তথ্য
  let positionText = "-";
  if (r.status === "Passed") {
    positionText = r.position + " of " + data.classSize;
  }

  let attendanceText = "-";
  if (data.attendance.days > 0) {
    attendanceText = data.attendance.percent + "% (" + (data.attendance.present + data.attendance.late) + " of " + data.attendance.days + " days)";
  }

  const info = makeElement("div", "rc-info");
  const infoLines = [
    ["Name", r.name],
    ["Student ID", studentCode({ id: r.studentId, admissionDate: data.admissionDate })],
    ["Class", classLabel(r.class, r.section)],
    ["Roll", r.roll],
    ["Father's name", data.fatherName || data.guardian || "-"],
    ["Position in class", positionText],
    ["Attendance", attendanceText]
  ];
  for (let i = 0; i < infoLines.length; i++) {
    const line = makeElement("div", "rc-line");
    line.append(makeElement("span", "", infoLines[i][0]));
    line.append(makeElement("b", "", infoLines[i][1]));
    info.append(line);
  }
  card.append(info);

  // subject-এর table
  const table = document.createElement("table");
  table.className = "rc-table";

  const head = document.createElement("tr");
  const heads = ["Code", "Subject", "Full marks", "Marks", "Grade", "Point"];
  for (let i = 0; i < heads.length; i++) {
    head.append(makeElement("th", "", heads[i]));
  }
  table.append(head);

  for (let i = 0; i < r.subjects.length; i++) {
    const s = r.subjects[i];
    const tr = document.createElement("tr");

    let name = s.name;
    if (s.optional) {
      name = name + " (4th subject)";
    }

    let marksText = "-";
    let pointText = "-";
    if (s.marks !== null) {
      marksText = String(s.marks);
      pointText = s.point.toFixed(2);
    }

    tr.append(makeElement("td", "", s.code || "-"));
    tr.append(makeElement("td", "rc-subject", name));
    tr.append(makeElement("td", "", s.fullMarks));
    tr.append(makeElement("td", "", marksText));
    let gradeClass = "";
    if (s.grade === "F") {
      gradeClass = "rc-fail"; // fail হলে লাল
    }
    tr.append(makeElement("td", gradeClass, s.grade));
    tr.append(makeElement("td", "", pointText));
    table.append(tr);
  }

  // মোট
  const totalRow = document.createElement("tr");
  totalRow.className = "rc-total";
  totalRow.append(makeElement("td", "", ""));
  totalRow.append(makeElement("td", "rc-subject", "Total"));
  totalRow.append(makeElement("td", "", r.fullTotal));
  totalRow.append(makeElement("td", "", r.total));
  totalRow.append(makeElement("td", "", r.grade));
  totalRow.append(makeElement("td", "", gpaText(r.gpa)));
  table.append(totalRow);

  // ছোট screen-এ table যেন card-এর বাইরে না যায়, তাই একটা box-এর ভেতরে রাখি
  const tableBox = makeElement("div", "rc-table-box");
  tableBox.append(table);
  card.append(tableBox);

  // ফলাফলের বড় box
  const summary = makeElement("div", "rc-summary");
  const gpaBox = makeElement("div", "rc-gpa");
  gpaBox.append(makeElement("span", "", "GPA"));
  gpaBox.append(makeElement("strong", "", gpaText(r.gpa)));
  summary.append(gpaBox);

  const gradeBox = makeElement("div", "rc-gpa");
  gradeBox.append(makeElement("span", "", "Grade"));
  gradeBox.append(makeElement("strong", "", r.grade));
  summary.append(gradeBox);

  const statusBox = makeElement("div", "rc-gpa rc-" + r.status.toLowerCase());
  statusBox.append(makeElement("span", "", "Result"));
  statusBox.append(makeElement("strong", "", r.status));
  summary.append(statusBox);

  card.append(summary);

  if (r.status === "Passed") {
    card.append(makeElement("p", "rc-note", "GPA without 4th subject: " + gpaText(r.gpaWithout4th)));
  }

  // grade-এর তালিকা ছোট করে
  let legend = "Grades: ";
  for (let i = 0; i < data.grades.length; i++) {
    const g = data.grades[i];
    legend = legend + g.grade + " " + g.minPercent + "%+ (" + g.point.toFixed(2) + ")";
    if (i < data.grades.length - 1) {
      legend = legend + ", ";
    }
  }
  card.append(makeElement("p", "rc-note", legend));

  // সই
  const signs = makeElement("div", "tc-signs rc-signs");
  signs.append(makeElement("span", "", "Class Teacher"));
  signs.append(makeElement("span", "", "Guardian"));
  signs.append(makeElement("span", "", "Head Teacher"));
  card.append(signs);

  return card;
}

// ---------- Student: নিজের result ----------

async function showMyResult() {
  if (isAdmin()) {
    return;
  }

  const box = $("myResultOutput");
  const examId = $("myExam").value;

  if (examId === "") {
    box.innerHTML = "";
    box.append(makeElement("p", "muted", "No results have been published yet."));
    lastReportCard = null;
    return;
  }

  try {
    const data = await api(API + "/report-card?exam=" + examId);
    lastReportCard = data;

    box.innerHTML = "";
    box.append(buildReportCard(data));

  } catch (err) {
    box.innerHTML = "";
    box.append(makeElement("p", "muted", err.message));
  }
}

// ---------- button ----------

$("rsClass").addEventListener("change", function () {
  fillSimpleSelect("rsSection", "All sections", sectionsOf($("rsClass").value));
});
$("rsShow").addEventListener("click", showMeritList);
$("rsPrint").addEventListener("click", printMeritList);

$("reportCardPrint").addEventListener("click", function () {
  if (lastReportCard) {
    printElement(buildReportCard(lastReportCard));
  }
});
$("reportCardClose").addEventListener("click", closeReportCard);
$("reportCardModal").addEventListener("click", function (e) {
  if (e.target === $("reportCardModal")) {
    closeReportCard();
  }
});
document.addEventListener("keydown", function (e) {
  if (e.key === "Escape") {
    closeReportCard();
  }
});

$("myExam").addEventListener("change", showMyResult);
$("myResultPrint").addEventListener("click", function () {
  if (lastReportCard) {
    printElement(buildReportCard(lastReportCard));
  } else {
    alert("There is no result to print yet.");
  }
});
