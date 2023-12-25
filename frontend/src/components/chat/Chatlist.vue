<script>
export default {
  data() {
    return {
      friends: [
        { name: 'John Doe', avatar: 'https://placekitten.com/32/32' },
        { name: 'Jane Smith', avatar: 'https://placekitten.com/32/32' },
        { name: 'David Johnson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Emily Davis', avatar: 'https://placekitten.com/32/32' },
        { name: 'Michael Wilson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Sarah Anderson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Brian Thompson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Olivia Martinez', avatar: 'https://placekitten.com/32/32' },
        { name: 'Christopher Robinson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Sophia Hall', avatar: 'https://placekitten.com/32/32' },
        { name: 'Daniel Miller', avatar: 'https://placekitten.com/32/32' },
        { name: 'Ava Garcia', avatar: 'https://placekitten.com/32/32' },
        { name: 'Matthew Lee', avatar: 'https://placekitten.com/32/32' },
        { name: 'Grace Brown', avatar: 'https://placekitten.com/32/32' },
        { name: 'Ethan Davis', avatar: 'https://placekitten.com/32/32' },
        { name: 'Chloe White', avatar: 'https://placekitten.com/32/32' },
        { name: 'Ryan Martinez', avatar: 'https://placekitten.com/32/32' },
        { name: 'Lily Taylor', avatar: 'https://placekitten.com/32/32' },
        { name: 'Jackson Wilson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Emma Harris', avatar: 'https://placekitten.com/32/32' },
      ],
    };
  },
};
</script>

<template>
    <div class="bg-gray-100 fixed right-0 border-l border-gray-200">
        <!-- Friends List -->
        <div class="overflow-y-auto bg-[#ffffff]">
        <!-- Header -->
        <div class="flex bg-[#4a1eb3] items-center shadow-md pl-6 font-merriweather text-white h-16">
            <p class="font-medium">Friends</p>
        </div>
        <div class="p-4 overflow-auto h-screen">
            <!-- Sample Friends List (replace with your data) -->
            <div v-for="(friend, index) in friends" :key="index" class="mb-2 flex items-center">
            <img :src="friend.avatar" :alt="friend.name" class="mr-2 h-8 w-8 rounded-full" />
            <p class="text-sm font-medium">{{ friend.name }}</p>
            </div>
        </div>
        </div>
    </div>
</template>