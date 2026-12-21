"""Reminders at each habit's usual time."""


# bondstone: REQ-REM-001
def due(habits, now):
    return [h for h in habits if h["usual_time"] == now.strftime("%H:%M")]
