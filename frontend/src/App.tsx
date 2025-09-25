import React, { useEffect, useState } from 'react';
export default function App(){
  const [lines, setLines] = useState<string[]>([]);
  useEffect(()=>{
    const es = new EventSource('http://localhost:8080/api/stream');
    es.onmessage = (e)=> setLines(s=>[e.data].concat(s).slice(0,50));
    return ()=> es.close();
  },[]);
  return (<div style={{padding:20}}>
    <h1>Smart Analytics Demo</h1>
    <div>Live events (most recent):</div>
    <pre style={{height:400,overflow:'auto',background:'#111',color:'#0f0',padding:10}}>{lines.join('\n')}</pre>
  </div>)
}
