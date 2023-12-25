<script setup>
import { ref } from 'vue';
import { sendRegister } from '../js_modules/requests.js';
import { formToObj } from '../js_modules/helpers';
    let error = ref()
    async function handleRegister(e) {
        console.log(formToObj(e))
        //error.value = await sendRegister(e)
    }
</script>

<template>
    
    <body class="overflow-hidden">
    <div class="grid grid-rows-[auto,1fr]">
        <router-link to="/login" class="login-link text-center p-3 text-lg shadow-xl w-1/6 mx-auto mt-5 cursor-pointer gradient-animation rounded">Login instead</router-link>
        <div class="flex flex-col items-center justify-center">
            <form id="registerForm" @submit.prevent="handleRegister" class="bg-slate-100 p-6 rounded-md shadow-xl w-1/4 mx-auto ">
                <input type="email" name="email" placeholder="Email*" class="w-full p-3 mb-4 border border-gray-400 rounded" required>
                <input type="text" name="firstName" placeholder="First Name*" class="w-full p-3 mb-4 border border-gray-400 rounded" required>
                <input type="text" name="lastName" placeholder="Last Name*" class="w-full p-3 mb-4 border border-gray-400 rounded" required>
                <p>Date of birth:</p>
                <input type="date" name="dateOfBirth" placeholder="Date of Birth*" class="w-full p-3 mb-4 border border-gray-400 rounded text-gray-500" required>
                <input type="text" name="aboutMe" placeholder="About Me" class="w-full p-3 mb-4 border border-gray-400 rounded">
                <input type="text" name="userName" placeholder="Username" class="w-full p-3 mb-4 border border-gray-400 rounded">
                <input type="password" name="password" placeholder="Password*" class="w-full p-3 mb-4 border border-gray-400 rounded">
                <p>Select a profile image:</p>
                <input type="file" name="profileImage" placeholder="Select an Image" class="w-full p-3 mb-4 border border-gray-400 rounded">
                
                <input type="submit" value="Register" class="w-full p-3 text-white text-lg cursor-pointer gradient-animation rounded">
            </form>
        </div>
        <div v-if="error !== undefined" class="bg-red-200 border border-red-500 text-red-700 p-3 rounded m-4 text-center w-1/4 mx-auto">
            {{ error }}
        </div>
    </div>
    
    
    </body>
  </template>

<style>

    .gradient-animation {
        background: linear-gradient(45deg, #008cff, #ec3258, #fcda00);
        background-size: 400% 400%;
        animation: gradient 6s ease infinite;
    }
    @keyframes gradient {
        0% {
            background-position: 0 50%;
        }
        20% {
            background-position: 20% 50%;
        }
        40% {
            background-position: 40% 50%;
        }
        60% {
            background-position: 60% 50%;
        }
        80% {
            background-position: 80% 50%;
        }
        100% {
            background-position: 0 50%;
        }
    }
</style>