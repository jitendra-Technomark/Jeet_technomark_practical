# Question 3:
## Answer: 
In go project we ususally use the generic type like struct when we work with the APIs. But when we need to add the polymorphism in that so we can use interface and we can bind our data and funciton. So, we'll perform more type safety in that case.

# Question 5:
## Answer:
For performance management we can use multiple approach. First, I'll start with indexing the column in the database. We can use the syncronization to not overload our thread with the task. We'll use column names instead of * from the sql queries. We'll bind the data and types properly.
We can also manage the the APIs so it'll not call unwanted. we can use tools like sync, rate limmitter etc. and for sql we'll use faster tools like sqlx.


# Question 4:
## Answer:
It i am creating a custom package that can use by my other team member then I'll try to use the stable version of go package that can use by multiple version and mostly the current version. We'll also maintain all the dependency in the go.mod file with the appropriate versions. Also it should be more dynamic so our team member won't feel stress to understand the functions. The main thing we should keep in mind while creatiing this kind of custom package, we need to perfom proper error handling so the user can understand the error logs.