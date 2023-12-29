<script setup>
import { userComponent } from '../js_modules/reactive_elements/userComponent';
import FollowButton from './followButton/FollowButton.vue';
    
userComponent.value.userInfo.aboutMe = "I am ugly and i'm proud"
</script>


<template>
    <div class="flex flex-col bg-[#423955] h-30 w-50"> <!-- Avatar -->
        <img src="/favicon.ico" class="flex bg-[#ffffff] w-40 mt-10 ml-60">
      </div> 
    <p class="mt-10">First Name: {{ userComponent.userInfo.firstName }} <span> Nickname: {{ userComponent.userInfo.userName }} </span> Last Name: {{ userComponent.userInfo.lastName }}</p>
        <p>Email: {{ userComponent.userInfo.email }}</p>
        <p>Date of Birth: {{ userComponent.userInfo.dateOfBirth }}</p>
        <p>About Me: {{ userComponent.userInfo.aboutMe }}</p>
        <FollowButton></FollowButton>
        <button>Turn profile private</button>
</template>