I will implement the user profile update and password change functionality for the Admin UI user center.

### 1. Backend Implementation (Console)
I will add the necessary API endpoint to handle password updates, as the profile update endpoint already exists.

*   **Service Layer (`console/services/user_service.go`)**:
    *   Add `UpdatePassword(userID uint, oldPassword, newPassword string) error` method.
    *   This method will verify the `oldPassword` using `bcrypt` and then update the user's password with the new hashed password.

*   **Handler Layer (`console/handlers/user_handler.go`)**:
    *   Define `UpdatePasswordRequest` struct with `old_password` and `new_password` fields.
    *   Add `UpdatePassword` handler method to validate the request and call the service.

*   **Router (`console/router/router.go`)**:
    *   Register the new route: `PUT /api/v1/user/password` linking to `userHandler.UpdatePassword`.

### 2. Frontend Implementation (Admin UI)
I will connect the static user center page to the backend APIs.

*   **API Client (`admin-ui/src/api/user.ts`)**:
    *   Add `updateUserInfo(data: any)` function calling `PUT /api/v1/user/info`.
    *   Add `updateUserPassword(data: any)` function calling `PUT /api/v1/user/password`.

*   **User Center View (`admin-ui/src/views/system/user-center/index.vue`)**:
    *   **Data Initialization**: Replace static data with `userStore.getUserInfo`.
    *   **Profile Update**: Implement the `edit` function to call `updateUserInfo` and refresh local user data on success.
    *   **Password Update**: Implement the `editPwd` function to validate inputs (match confirmation) and call `updateUserPassword`.
