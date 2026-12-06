// dashboard.js - dashboard-এর সংখ্যা আর আজকের হাজিরা (teacher আর admin)

async function loadDashboard() {
  if (!isAdmin()) {
    return; 
  }

  try {
    const data = await api(API + "/dashboard");

    
    $("dbStudents").textContent = data.totalStudents;
    $("dbTeachers").textContent = data.totalTeachers;
    $("dbClasses").textContent = data.totalClasses;

    
    if (data.academicYear) {
      $("dbYear").textContent = "Academic year " + data.academicYear;
    } else {
      $("dbYear").textContent = "";
    }

    
    showAttendanceCard(data.attendance);

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function showAttendanceCard(att) {
  let dateText = new Date(att.date).toDateString();

  if (att.weekend) {
    dateText = dateText + " (Weekly holiday)";
  } else {
    dateText = dateText + " - " + att.percent + "% in school";
  }
  $("dbAttDate").textContent = dateText;

  
  let total = att.total;
  if (total === 0) {
    total = 1; 
  }
  $("barPresent").style.width = (att.present * 100 / total) + "%";
  $("barLate").style.width = (att.late * 100 / total) + "%";
  $("barAbsent").style.width = (att.absent * 100 / total) + "%";

  $("dbPresent").textContent = att.present;
  $("dbLate").textContent = att.late;
  $("dbAbsent").textContent = att.absent;
  $("dbNotMarked").textContent = att.notMarked;
}
