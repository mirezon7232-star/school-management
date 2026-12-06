

async function loadGroups() {
  if (!isAdmin()) {
    return;
  }

  try {
    await fillClassDropdown("grpClass", "");
    showGroups();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function showGroups() {
  const className = $("grpClass").value;

  setHead("grpHead", ["GROUP", "STUDENTS", "ACTION"]);
  const body = $("grpTable");
  body.innerHTML = "";

  if (className === "") {
    return;
  }

  try {
    const list = await api(API + "/groups?class=" + encodeURIComponent(className));

    if (list.length === 0) {
      body.append(emptyRow(3, className + " has no groups."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      const g = list[i];
      const tr = textRow([g.name, g.students]);

      const td = document.createElement("td");
      if (g.students === 0) {
        td.append(actionButton("Remove", function () { removeGroup(g); }, true));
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

async function removeGroup(g) {
  if (!confirm("Remove the " + g.name + " group of " + g.class + "?")) {
    return;
  }

  try {
    await api(API + "/groups?id=" + g.id, { method: "DELETE" });
    showGroups();
    fillStudentTools();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("groupForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/groups", jsonRequest("POST", {
      class: $("grpClass").value,
      name: $("grpName").value.trim()
    }));

    showMessage("dashMessage", "Group added.");
    $("grpName").value = "";
    showGroups();
    fillStudentTools();
    fillSubjectGroups(); // subjects.js - subject form-এর group dropdown

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("grpClass").addEventListener("change", showGroups);
