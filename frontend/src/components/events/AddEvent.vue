<script setup>

</script> 

<template>
    <div id="addeventform" :style="{ display: 'none' }" class="centerContent border border-gray-200 rounded shadow-sm justify-center bg-[#ffffff] p-16 pt-12">
        <h1 class="text-center mb-4 pb-2 pl-1 text-4xl font-medium font-merriweather">Create event</h1>
        <form class="flex flex-col">
            <p class="mb-1">Title</p>
        <input type="text" class="m-2 rounded border-2 border-purple-500 p-2" name="eventtitle">
        <p class="mb-1">Description</p>
        <textarea name="eventdescription" :style="{ resize: 'none' }" class="flex m-2 rounded border-2 border-purple-500 p-2"></textarea>
        <p class="mb-1">Day/Time</p>
        <input type="text" class="flex m-2 rounded border-2 border-purple-500 p-2" name="daytime">
        <input type="submit" class="hoverButton gradient-animation mt-8 mb-4 w-52 pl-12 pr-12 pt-2 pb-2 text-white font-bold rounded" value="Create event">
    </form>
    </div>
</template>