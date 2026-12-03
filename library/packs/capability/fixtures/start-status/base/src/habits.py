"""Habits: create them."""


# bondstone: REQ-HAB-001
def create_habit(store, name, usual_time):
    habit = {"name": name, "usual_time": usual_time}
    store.append(habit)
    return habit
