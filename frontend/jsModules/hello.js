export default {
    data() {
        return {
            // have it put the users' data here
            loaded : true,
            hello : "hello"
        }
        
    },
    methods: {
        // have classes here to load the user data
        createHello
    }
}

function createHello() {
    return class {constructor() {
        let world = "world"
        this.hello = world
    }}
}