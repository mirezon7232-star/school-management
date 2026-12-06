

let guardianList = [];

async function loadGuardians() {
  if (!isAdmin()) {
    return;
  }

  try {
    guardianList = await api(API + "/guardians");
    showGuardians();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function showGuardians() {
  setHead("guardianHead", ["STUDENT", "CLASS", "GUARDIAN", "RELATION", "PHONE", "FATHER", "MOTHER", ""]);

  const body = $("guardianTable");
  body.innerHTML = "";

  const search = $("guardianSearch").value.trim().toLowerCase();
  let shown = 0;

  for (let i = 0; i < guardianList.length; i++) {
    const row = guardianList[i];
    const g = row.guardianInfo;


    const allText = (row.studentName + " " + row.guardianName + " " + g.phone + " " +
      g.fatherName + " " + g.motherName).toLowerCase();
    if (search !== "" && !allText.includes(search)) {
      continue;
    }

    let classText = row.class;
    if (row.section) {
      classText = classText + " (" + row.section + ")";
    }

    const tr = textRow([
      row.studentName,
      classText + ", roll " + row.roll,
      row.guardianName || "-",
      g.relation || "-",
      g.phone || "-",
      g.fatherName || "-",
      g.motherName || "-"
    ]);

    const td = document.createElement("td");
    td.append(actionButton("Edit", function () { editGuardian(row); }));
    tr.append(td);

    body.append(tr);
    shown++;
  }

  if (shown === 0) {
    body.append(emptyRow(8, "No guardians found."));
  }
}

function editGuardian(row) {
  const g = row.guardianInfo;

  $("geStudentId").value = row.studentId;
  $("guardianEditTitle").textContent = "Edit guardian of " + row.studentName;
  $("geName").value = row.guardianName || "";
  $("geRelation").value = g.relation || "";
  $("gePhone").value = g.phone || "";
  $("geOccupation").value = g.occupation || "";
  $("geFather").value = g.fatherName || "";
  $("geMother").value = g.motherName || "";

  $("guardianEditForm").style.display = "block";
  $("geName").focus();
}

function hideGuardianForm() {
  $("guardianEditForm").reset();
  $("guardianEditForm").style.display = "none";
}

$("guardianEditForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  const id = $("geStudentId").value;

  try {
    await api(API + "/student/guardian?id=" + encodeURIComponent(id), jsonRequest("PUT", {
      guardianName: $("geName").value.trim(),
      guardianInfo: {
        relation: $("geRelation").value.trim(),
        phone: $("gePhone").value.trim(),
        occupation: $("geOccupation").value.trim(),
        fatherName: $("geFather").value.trim(),
        motherName: $("geMother").value.trim()
      }
    }));

    showMessage("dashMessage", "Guardian information saved.");
    hideGuardianForm();
    await loadStudents(); 

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("geCancel").addEventListener("click", hideGuardianForm);
$("guardianSearch").addEventListener("input", showGuardians);
