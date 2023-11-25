<script setup>
import { ref } from 'vue';
import { sendRegister } from '../jsModules/requests.js';
    let error = ref()
    async function handleRegister(e) {
        error.value = await sendRegister(e)
    }
    
</script>

<template>
    <form id="registerForm" @submit.prevent="handleRegister">
        <input type="email" name="email" placeholder="Email">
        <input type="text" name="firstName" placeholder="First Name">
        <input type="text" name="lastName" placeholder="Last Name">
        <input type="text" name="userName" placeholder="Username">
        <input type="date" name="dateOfBirth" placeholder="Date of Birth">
        <input type="password" name="password" placeholder="Password">
        <input type="submit" value="Register">
        <a href="/login" class="login-link">Login</a>
    </form>
    <div v-if="error!=undefined" class="demo-alert-box">
        {{ error }}
    </div>
</template>

<style lang="css" scoped>
  @import '../assets/register.css';
</style>