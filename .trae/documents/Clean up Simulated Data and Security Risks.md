# Frontend Sanitation Plan

## 1. Remove Login Auto-fill
*   **Target File**: `admin-ui/src/views/auth/login/index.vue`
*   **Action**: Remove the `setupAccount` function and its invocation in the `onMounted` lifecycle hook. This prevents the login form from being pre-filled with test credentials (`admin/admin123`).

## 2. Remove Dead Mock Code
*   **Target File**: `admin-ui/src/mock/temp/formData.ts`
*   **Action**: Delete this file as it contains unused hardcoded test data (fake users and roles) and is not imported by the main application.
