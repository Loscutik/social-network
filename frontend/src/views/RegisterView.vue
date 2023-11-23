<script setup>
import { sendRegister } from '../jsModules/requests.js';

// have it display the error from sendRegister here
</script>

<template>
    <a href="/">Main page button (remove when login working)</a>
    <form id="loginForm" @submit.prevent="sendRegister">
        <input type="email" name="email" placeholder="email">
        <input type="text" name="firstName" placeholder="First Name">
        <input type="text" name="lastName" placeholder="Last Name">
        <input type="text" name="userName" placeholder="Username">
        <input type="text" name="dateOfBirth" placeholder="DATEOFBIRTH INPUT TYPE CALENDAR????">
        <input type="password" name="password" placeholder="Password">
        <input type="submit" value="Register">
    </form>
    <a href="/login">Login</a>
</template>