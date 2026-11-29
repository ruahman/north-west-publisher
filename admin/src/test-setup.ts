// jsdom doesn't implement scrolling, and the router calls it for scroll restoration.
window.scrollTo = () => {};
