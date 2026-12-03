"""Habits: create, archive and share them."""


# bondstone: REQ-HAB-001
def create_habit(store, name, usual_time):
    habit = {"name": name, "usual_time": usual_time, "archived": False}
    store.append(habit)
    return habit


# bondstone: REQ-HAB-003
def archive_habit(habit):
    habit["archived"] = True


# bondstone: REQ-HAB-005
def share_link(habit):
    return "https://example.org/habit/" + habit["name"]
