

async function loadAcademicYears() {
  if (!isAdmin()) {
    return;
  }

  try {
    const list = await api(API + "/academic-years");

    setHead("yearHead", ["YEAR", "STARTS", "ENDS", "STATUS", "ACTION"]);
    const body = $("yearTable");
    body.innerHTML = "";

    if (list.length === 0) {
      body.append(emptyRow(5, "No academic year yet. Add this year above."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      const y = list[i];
      const tr = textRow([y.name, y.startDate, y.endDate]);

      const statusCell = document.createElement("td");
      if (y.current) {
        statusCell.append(makeElement("span", "tag paid", "Current"));
      } else {
        statusCell.textContent = "-";
      }
      tr.append(statusCell);

      const actionCell = document.createElement("td");
      if (!y.current) {
        actionCell.append(actionButton("Make current", function () { makeYearCurrent(y); }));
        actionCell.append(actionButton("Remove", function () { removeYear(y); }, true));
      }
      tr.append(actionCell);

      body.append(tr);

      if (y.current && parseInt(y.name) > 2000) {
        $("exYear").value = parseInt(y.name);
      }
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function makeYearCurrent(y) {
  if (!confirm("Make " + y.name + " the current academic year?")) {
    return;
  }

  try {
    await api(API + "/academic-year/current?id=" + y.id, { method: "POST" });
    showMessage("dashMessage", y.name + " is now the current academic year.");
    loadAcademicYears();
    loadDashboard();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function removeYear(y) {
  if (!confirm("Remove academic year " + y.name + "?")) {
    return;
  }

  try {
    await api(API + "/academic-years?id=" + y.id, { method: "DELETE" });
    loadAcademicYears();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("yearForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/academic-years", jsonRequest("POST", {
      name: $("yrName").value.trim(),
      startDate: $("yrStart").value,
      endDate: $("yrEnd").value
    }));

    $("yearForm").reset();
    showMessage("dashMessage", "Academic year added.");
    loadAcademicYears();
    loadDashboard();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("yrName").addEventListener("change", function () {
  const year = parseInt($("yrName").value);
  if (year > 2000 && $("yrStart").value === "" && $("yrEnd").value === "") {
    $("yrStart").value = year + "-01-01";
    $("yrEnd").value = year + "-12-31";
  }
});
