<script setup>
    import { sendLogin } from '../jsModules/requests.js';
    import { ref } from 'vue';
    let error = ref()
    async function handleLogin(e) {
        error.value = await sendLogin(e)
        console.log(error.value)
    }

</script>

<template>
    <form id="loginForm" @submit.prevent="handleLogin">
        <input type="text" name="username" placeholder="Username">
        <input type="password" name="password" placeholder="Password">
        <input type="submit" value="Login">
    </form>
    <div v-if="error!=undefined" class="demo-alert-box">
        {{ error }}
    </div>
    
</template>