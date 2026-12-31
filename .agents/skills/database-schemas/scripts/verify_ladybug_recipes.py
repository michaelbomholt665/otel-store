import ladybug
from importlib.metadata import version

def database():
    db=ladybug.Database(buffer_pool_size=64*1024*1024,max_num_threads=2)
    return db,ladybug.Connection(db)

def rows(c,q,p=None):
    return c.execute(q,p or {}).get_all()

def rejects(c,q):
    try: rows(c,q)
    except RuntimeError: return
    raise AssertionError('Expected rejection: '+q)

db,c=database()
for q in [
'CREATE NODE TABLE Person(id STRING PRIMARY KEY)',
'CREATE NODE TABLE Company(id STRING PRIMARY KEY)',
'CREATE REL TABLE WorkedAt(FROM Person TO Company, stint STRING, role STRING)',
"CREATE (:Person {id:'p'}), (:Company {id:'c'})"]: rows(c,q)
q='MATCH (p:Person {id:$person}), (c:Company {id:$company}) MERGE (p)-[w:WorkedAt {stint:$stint}]->(c) ON CREATE SET w.role=$role ON MATCH SET w.role=$role'
for stint,role in [('s1','Engineer'),('s1','Lead'),('s2','Engineer')]: rows(c,q,dict(person='p',company='c',stint=stint,role=role))
assert rows(c,'MATCH ()-[w:WorkedAt]->() RETURN w.stint,w.role ORDER BY w.stint')==[['s1','Lead'],['s2','Engineer']]
print('PASS repeated facts, retry, mutable role')
for q in ['CREATE NODE TABLE Employment(id STRING PRIMARY KEY)', 'CREATE REL TABLE EmpPerson(FROM Employment TO Person, MANY_ONE)', "CREATE (:Employment {id:'e'}), (:Person {id:'p2'})"]: rows(c,q)
assert rows(c,'MATCH (e:Employment) RETURN count(e)')==[[1]]
rows(c,"MATCH (e:Employment {id:'e'}),(p:Person {id:'p'}) CREATE (e)-[:EmpPerson]->(p)")
rejects(c,"MATCH (e:Employment {id:'e'}),(p:Person {id:'p2'}) CREATE (e)-[:EmpPerson]->(p)")
print('PASS MANY_ONE at most one, zero permitted')
rejects(c,"CREATE (:Person {id:'p'})")
rejects(c,"MATCH (p:Person {id:'p'}) DELETE p")
print('PASS duplicate PK and connected deletion rejected')
db2,c2=database()
for q in ['CREATE NODE TABLE Method(symbol STRING PRIMARY KEY, file_path STRING, resolved BOOLEAN DEFAULT false, external BOOLEAN DEFAULT false)', 'CREATE REL TABLE Calls(FROM Method TO Method, site STRING)', "CREATE (:Method {symbol:'caller',resolved:true})"]: rows(c2,q)
q='MATCH (caller:Method {symbol:$caller}) MERGE (callee:Method {symbol:$callee}) MERGE (caller)-[:Calls {site:$site}]->(callee)'
for _ in range(2): rows(c2,q,dict(caller='caller',callee='target',site='site1'))
q='MERGE (m:Method {symbol:$symbol}) ON CREATE SET m.resolved=true,m.file_path=$path ON MATCH SET m.resolved=true,m.file_path=$path'
rows(c2,q,dict(symbol='target',path='target.py'))
rows(c2,"MATCH (m:Method {symbol:'target'}) SET m.resolved=false,m.file_path=NULL")
rows(c2,q,dict(symbol='target',path='renamed.py'))
assert rows(c2,"MATCH (:Method {symbol:'caller'})-[r:Calls]->(m:Method {symbol:'target'}) RETURN count(r),m.resolved,m.file_path")==[[1,True,'renamed.py']]
rows(c2,"CREATE (:Method {symbol:'orphan'}), (:Method {symbol:'outgoing'})")
rows(c2,"MATCH (a:Method {symbol:'outgoing'}),(b:Method {symbol:'caller'}) CREATE (a)-[:Calls {site:'site2'}]->(b)")
rows(c2,'MATCH (m:Method) WHERE m.resolved=false AND NOT EXISTS { MATCH (m)-[]-() } DELETE m')
assert rows(c2,"MATCH (m:Method) RETURN m.symbol ORDER BY m.symbol")==[['caller'],['outgoing'],['target']]
print('PASS stub hydration, demotion, return and incident-edge cleanup')
rows(c2,"MATCH (m:Method {symbol:'caller'}) CREATE (m)-[:Calls {site:'loop'}]->(m)")
for q in ['MATCH p=(a:Method)-[:Calls* TRAIL 1..3]->(b:Method) WHERE a.symbol=$symbol RETURN b.symbol', 'MATCH p=(a:Method)-[:Calls* ACYCLIC 1..3]->(b:Method) WHERE a.symbol=$symbol AND is_acyclic(p) RETURN b.symbol']:
 result=rows(c2,q,dict(symbol='caller'))
 assert result
print('PASS bounded TRAIL and whole-path acyclicity syntax')
print('Runtime: ladybug '+version('ladybug')+'; Python binding; isolated in-memory databases; sequential writes only')
