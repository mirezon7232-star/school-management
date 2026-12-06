// marks.js - Marks entry

let marksRows = [];
let marksSubject = null;

// student-দের মধ্যে যত class আছে (একবার করে)
function studentClasses() {
  const list = [];
  for (let i = 0; i < students.length; i++) {
    if (!list.includes(students[i].class)) {
      list.push(students[i].class);
    }
  }
  list.sort();
  return list;
}

// একটা class-এ যত section আছে
function sectionsOf(className) {
  const list = [];
  for (let i = 0; i < students.length; i++) {
    const s = students[i];
    if (s.class === className && s.section && !list.includes(s.section)) {
      list.push(s.section);
    }
  }
  list.sort();
  return list;
}

// dropdown ভরা, আগের বাছাই থাকলে সেটাই রাখি
function fillSimpleSelect(selectId, firstText, values) {
  const select = $(selectId);
  const oldValue = select.value;

  select.innerHTML = "";
  if (firstText !== "") {
    select.add(new Option(firstText, ""));
  }
  for (let i = 0; i < values.length; i++) {
    select.add(new Option(values[i], values[i]));
  }

  select.value = oldValue;
  // আগের বাছাই না থাকলে প্রথমটা বাছাই করি
  if (select.selectedIndex === -1 && select.options.length > 0) {
    select.selectedIndex = 0;
  }
}

function fillMarksSelects() {
  fillSimpleSelect("mkClass", "", studentClasses());
  fillSimpleSelect("mkSection", "All sections", sectionsOf($("mkClass").value));
  fillMarksSubjects();
}

async function fillMarksSubjects() {
  const className = $("mkClass").value;
  const select = $("mkSubject");
  const oldValue = select.value;

  select.innerHTML = "";

  if (className === "") {
    select.add(new Option("Choose a class first", ""));
    return;
  }

  try {
    const list = await api(API + "/subjects?class=" + encodeURIComponent(className));

    if (list.length === 0) {
      select.add(new Option("No subjects - add them first", ""));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      let text = list[i].name;
      if (list[i].optional) {
        text = text + " (4th)";
      }
      select.add(new Option(text, list[i].id));
    }

    select.value = oldValue;
    if (select.selectedIndex === -1) {
      select.selectedIndex = 0;
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function showMarksTable() {
  const examId = $("mkExam").value;
  const subjectId = $("mkSubject").value;

  if (examId === "" || subjectId === "") {
    $("mkHint").textContent = "Choose an exam, class and subject first.";
    return;
  }

  try {
    const data = await api(API + "/marks?exam=" + examId + "&subject=" + subjectId +
      "&section=" + encodeURIComponent($("mkSection").value));

    marksSubject = data.subject;
    marksRows = data.rows;

    $("mkHint").textContent = marksSubject.name + " (" + marksSubject.class + "), full marks " +
      marksSubject.fullMarks + ". Leave a box empty if the marks are not ready.";

    drawMarksTable();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function drawMarksTable() {
  setHead("mkHead", ["ROLL", "NAME", "SECTION", "MARKS", "GRADE"]);
  const body = $("mkTable");
  body.innerHTML = "";

  if (marksRows.length === 0) {
    body.append(emptyRow(5, "No students in this class."));
    return;
  }

  for (let i = 0; i < marksRows.length; i++) {
    const row = marksRows[i];
    const tr = textRow([row.roll, row.name, row.section || "-"]);

    const input = makeElement("input", "marks-input");
    input.type = "number";
    input.min = "0";
    input.max = String(marksSubject.fullMarks);
    input.setAttribute("aria-label", "Marks of " + row.name);
    if (row.marks !== null) {
      input.value = row.marks;
    }

    const gradeCell = makeElement("td", "marks-grade");

    // নম্বর লিখলেই grade দেখাই
    input.oninput = function () {
      if (input.value === "") {
        row.marks = null;
      } else {
        row.marks = Number(input.value);
      }
      showRowGrade(row, gradeCell, input);
    };

    const inputCell = document.createElement("td");
    inputCell.append(input);
    tr.append(inputCell, gradeCell);
    body.append(tr);

    showRowGrade(row, gradeCell, input);
  }
}

function showRowGrade(row, gradeCell, input) {
  input.classList.remove("bad");

  if (row.marks === null) {
    gradeCell.textContent = "-";
    return;
  }

  if (row.marks < 0 || row.marks > marksSubject.fullMarks || !Number.isInteger(row.marks)) {
    gradeCell.textContent = "Check";
    input.classList.add("bad");
    return;
  }

  const g = gradeOf(row.marks, marksSubject.fullMarks);
  gradeCell.textContent = g.grade + " (" + g.point.toFixed(2) + ")";
}

$("mkSave").addEventListener("click", async function () {
  if (!marksSubject || marksRows.length === 0) {
    return;
  }

  const records = [];
  for (let i = 0; i < marksRows.length; i++) {
    const m = marksRows[i].marks;

    if (m !== null && (m < 0 || m > marksSubject.fullMarks || !Number.isInteger(m))) {
      showMessage("dashMessage", "Check the marks of " + marksRows[i].name + " (0 to " + marksSubject.fullMarks + ", whole number).", "error");
      return;
    }

    records.push({ studentId: marksRows[i].studentId, marks: m });
  }

  try {
    await api(API + "/marks", jsonRequest("POST", {
      exam: Number($("mkExam").value),
      subject: marksSubject.id,
      records: records
    }));
    showMessage("dashMessage", marksSubject.name + " marks saved.");
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("mkClass").addEventListener("change", async function () {
  fillSimpleSelect("mkSection", "All sections", sectionsOf($("mkClass").value));
  await fillMarksSubjects();
  showMarksTable();
});

$("mkSection").addEventListener("change", showMarksTable);
$("mkSubject").addEventListener("change", showMarksTable);
$("mkExam").addEventListener("change", showMarksTable);
$("mkShow").addEventListener("click", showMarksTable);
