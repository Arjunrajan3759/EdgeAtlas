import adapter from '@sveltejs/adapter-static';
export default {kit:{csp:{mode:'hash',directives:{'script-src':['self']}},adapter:adapter({fallback:'200.html'})}};
