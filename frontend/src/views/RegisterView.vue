<script setup>
import { ref } from 'vue';
import { sendRegister } from '../jsModules/requests.js';
    let error = ref()
    async function handleRegister(e) {
        error.value = await sendRegister(e)
    }
    
</script>

<template>
    <a href="/">Main page button (remove when login working)</a>
    <form id="loginForm" @submit.prevent="handleRegister">
        <input type="email" name="email" placeholder="email">
        <input type="text" name="firstName" placeholder="First Name">
        <input type="text" name="lastName" placeholder="Last Name">
        <input type="text" name="userName" placeholder="Username">
        <input type="text" name="dateOfBirth" placeholder="DATEOFBIRTH INPUT TYPE CALENDAR????">
        <input type="password" name="password" placeholder="Password">
        <input type="submit" value="Register">
    </form>
    <div v-if="error!=undefined" class="demo-alert-box">
        {{ error }}
    </div>
    <a href="/login">Login</a>
</template>