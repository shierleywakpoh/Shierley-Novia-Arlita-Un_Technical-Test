# Stability Team Technical Test
This repository contains my solution for the technical test. I have debugged the existing codebase, improved the error handling, and added new functionality to ensure the API follows RESTful standards.

## Issues Identified & Fixed

Incorrect Status Code in getTaskById:
- Issue: The endpoint was returning an incorrect status code when a task ID was not found in the array.
- Fix: Updated the logic to return a 404 Not Found status code with a clear error message when the requested ID does not exist.

Improper Validation in deleteTask:
- Issue: The deletion logic did not properly validate if the target ID existed before attempting the operation.
- Fix: Added a comparison check between the input ID and the existing data. If no match is found, the API now returns a 404 Not Found instead of failing silently.

Empty Resource Representation:
- Issue: When the task list was empty, the API simply returned an empty array [] without context.
- Fix: Added a conditional check for the array length. If the collection is empty, the API now provides a descriptive message indicating that no data is available.

Duplicate ID Conflict:
- Issue: Lack of validation allowed for potential ID conflicts during data created.
- Fix: Implemented a check to ensure the input ID is unique. If the ID already exists in the array, the API returns a 400 Bad Request (or 409 Conflict) with an appropriate error message.

## Improvements Added
- To complete the CRUD functionality, I added a PUT endpoint for updating existing tasks.
- This endpoint includes validation to ensure the task exists before updating and handles the data persistence within the local array.