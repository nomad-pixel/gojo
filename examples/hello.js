console.log("start");

setTimeout(() => {
  console.log("timeout 1 (100ms)");
}, 100);

const a = ()  => {
  console.log("timeout 2 (50ms)");
}

let count = 0;
const id = setInterval(() => {
  console.log("interval tick", ++count);
  if (count >= 3) {
    console.log("clearInterval");
    clearInterval(id);
  }
}, 200);

a();

console.log("end");
