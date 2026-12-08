import QtQuick
import QtTest

// Waits two minutes: a check of the time limit of tools/qml-test.sh, not a test of the app (the name keeps it out
// of the run of all tests). With a short limit the run ends with exit 124:
//   GAMESPAPER_TIME_LIMIT=5s tools/qml-test.sh tools/qmltest/limit/wait.qml; echo $?
TestCase {
    name: "WaitsLong"
    function test_waits() { wait(120000); verify(true) }
}
